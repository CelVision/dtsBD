package engine

import (
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestGunButtZeroEffectAndNoWeaponFlags(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	w.Match.WeatherID = 2

	attID := w.AddPlayer("gunner", "m_0.gif", 4)
	refID := w.AddPlayer("bare_wp", "f_0.gif", 1)
	tgtID := w.AddPlayer("target", "f_1.gif", 2)

	att := w.actors[attID]
	ref := w.actors[refID]
	tgt := w.actors[tgtID]
	att.MapID, ref.MapID, tgt.MapID = 0, 0, 0
	att.BaseAtt, ref.BaseAtt = 60, 60
	att.Proficiencies["WP"] = 200
	ref.Proficiencies["WP"] = 200
	tgt.HP, tgt.MaxHP = 5000, 5000
	tgt.Equipment["body"] = nil

	// Empty 999-effect firearm stacked with elemental/impact/mini-blast flags MUST settle like a 0-effect weapon.
	att.Equipment["weapon"] = &config.ItemSpec{
		Name:   "测试神器重炮",
		Kind:   "WG",
		Effect: 999,
		Stack:  -1,
		Flags:  []string{"u", "f", "N", "d", "r"},
	}
	// Baseline: 0-effect plain WP weapon.
	ref.Equipment["weapon"] = &config.ItemSpec{
		Name:   "零效果铁棒",
		Kind:   "WP",
		Effect: 0,
		Stack:  10,
	}

	outButt := w.ResolveCombatHit(att, tgt, CombatOpts{
		WeaponKey:   "WP",
		IsGunButt:   true,
		DmgMult:     1.0,
		SourceLabel: "枪托近战",
	})
	outZeroWP := w.ResolveCombatHit(ref, tgt, CombatOpts{
		WeaponKey:   "WP",
		DmgMult:     1.0,
		SourceLabel: "扑打",
	})

	if outButt.BaseAtt != outZeroWP.BaseAtt {
		t.Fatalf("expected gun-butt BaseAtt (%.2f) to equal 0-effect WP BaseAtt (%.2f)", outButt.BaseAtt, outZeroWP.BaseAtt)
	}
	if outButt.ElemDmg != 0 || outButt.ImpactTriggered || outButt.MiniBlastTriggered {
		t.Fatalf("expected gun-butt to ignore all weapon flags, got elem=%d impact=%v miniBlast=%v",
			outButt.ElemDmg, outButt.ImpactTriggered, outButt.MiniBlastTriggered)
	}
}

func TestBushAttackBriefReveal(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Obstacles = nil // Isolate bush concealment from walls
	if len(z.Bushes) == 0 {
		t.Fatalf("expected map 0 to have bushes")
	}
	bush := z.Bushes[0]

	hiderID := w.AddPlayer("bush_shooter", "f_0.gif", 4)
	watcherID := w.AddPlayer("watcher", "m_1.gif", 1)
	hider := w.actors[hiderID]
	watcher := w.actors[watcherID]

	hider.MapID, watcher.MapID = 0, 0
	hider.X, hider.Y = bush.X+bush.W*0.5, bush.Y+bush.H*0.5
	watcher.X, watcher.Y = WrapCoord(hider.X, MapSize), WrapCoord(bush.Y+bush.H+3.5, MapSize)
	w.Step(1)

	// Hidden inside bush before attacking
	snapBefore, _, _ := w.BuildSnapshotFor(1, watcherID)
	for _, av := range snapBefore.Actors {
		if av.ID == hiderID {
			t.Fatalf("expected bush occupant to stay hidden before attacking")
		}
	}

	// Attacking inside bush briefly reveals actor
	w.SetInput(hiderID, protocol.InputFrame{AimYaw: 1.57, ActionBit: protocol.ActionAttack})
	w.Step(2)
	if hider.BushRevealLeft <= 0 {
		t.Fatalf("expected BushRevealLeft > 0 after attacking in bush, got %v", hider.BushRevealLeft)
	}
	snapRevealed, _, _ := w.BuildSnapshotFor(2, watcherID)
	sawRevealed := false
	for _, av := range snapRevealed.Actors {
		if av.ID == hiderID {
			sawRevealed = true
			if !av.BushRevealed || av.Stealth {
				t.Fatalf("expected revealed actor view BushRevealed=true & Stealth=false, got %+v", av)
			}
		}
	}
	if !sawRevealed {
		t.Fatalf("expected bush attacker to be briefly visible to nearby watcher")
	}

	// Clear input and advance 48 ticks (~1.6s > 1.35s) -> conceals back into bush
	w.SetInput(hiderID, protocol.InputFrame{})
	for tick := uint64(3); tick <= 50; tick++ {
		w.Step(tick)
	}
	snapLater, _, _ := w.BuildSnapshotFor(50, watcherID)
	for _, av := range snapLater.Actors {
		if av.ID == hiderID {
			t.Fatalf("expected bush reveal timer to expire and conceal hider again")
		}
	}
}

func TestCorpseExtendedTTL(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	tgtID := w.AddPlayer("loot_carrier", "f_2.gif", 2)
	tgt := w.actors[tgtID]
	tgt.MapID = 0
	tgt.Money = 250

	w.mu.Lock()
	w.spawnCorpseLocked(tgt)
	w.mu.Unlock()

	if len(z.Corpses) == 0 {
		t.Fatalf("expected spawned corpse in map 0")
	}
	for _, cp := range z.Corpses {
		if cp.TTL < 179.0 {
			t.Fatalf("expected extended corpse TTL >= 180s, got %v", cp.TTL)
		}
	}
}

func TestChargeCollisionStunAndWFPhasePreRevealGhost(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Obstacles = nil

	// 1. Club 1 Charge stuns enemy collided along charge path
	chargerID := w.AddPlayer("charger", "m_0.gif", 1)
	victimID := w.AddPlayer("victim", "f_1.gif", 2)
	charger := w.actors[chargerID]
	victim := w.actors[victimID]
	charger.MapID, victim.MapID = 0, 0
	charger.X, charger.Y = 45.0, 45.0
	victim.X, victim.Y = 46.2, 45.0
	victim.HP, victim.MaxHP = 5000, 5000
	w.Step(1)

	w.SetInput(chargerID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionMobilityTap})
	for tick := uint64(2); tick <= 12; tick++ {
		w.Step(tick)
	}
	if victim.StunLeft <= 0.4 {
		t.Fatalf("expected Club 1 charge collision to stun victim (~1.0s), got StunLeft=%v", victim.StunLeft)
	}

	// 2. Club 9 WF Phase: windup -> full invis to human enemies -> 0.5s pre-reveal spectral ghost -> full invis to bots
	wfID := w.AddPlayer("wf_phaser", "f_3.gif", 9)
	watcherID := w.AddPlayer("human_watcher", "m_3.gif", 2)
	wf := w.actors[wfID]
	watcher := w.actors[watcherID]
	wf.MapID, watcher.MapID = 0, 0
	wf.X, wf.Y = 30.0, 30.0
	watcher.X, watcher.Y = 33.0, 30.0

	var bot *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			bot = a
			break
		}
	}

	// Trigger wf_phase windup
	w.SetInput(wfID, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap})
	w.Step(13)
	snapWindup, _, _ := w.BuildSnapshotFor(13, watcherID)
	sawWindupHalo := false
	for _, av := range snapWindup.Actors {
		if av.ID == wfID && av.PhaseWindupPct > 0 {
			sawWindupHalo = true
		}
	}
	if !sawWindupHalo {
		t.Fatalf("expected WF phase windup to broadcast PhaseWindupPct > 0")
	}

	// Advance past windup into active phase (> 0.5s remaining -> completely invisible to human enemy)
	w.SetInput(wfID, protocol.InputFrame{})
	for tick := uint64(14); tick <= 30; tick++ {
		w.Step(tick)
	}
	if wf.PhaseLeft <= 0.5 {
		t.Fatalf("expected active WF PhaseLeft > 0.5, got %v", wf.PhaseLeft)
	}
	snapInvis, _, _ := w.BuildSnapshotFor(30, watcherID)
	for _, av := range snapInvis.Actors {
		if av.ID == wfID {
			t.Fatalf("expected WF caster to be invisible when PhaseLeft > 0.5 (PhaseLeft=%.2f)", wf.PhaseLeft)
		}
	}

	// Enter final 0.5s pre-reveal spectral ghost window
	w.mu.Lock()
	wf.PhaseLeft = 0.42
	w.mu.Unlock()
	snapGhost, _, _ := w.BuildSnapshotFor(31, watcherID)
	sawGhost := false
	for _, av := range snapGhost.Actors {
		if av.ID == wfID {
			sawGhost = true
			if av.PhaseLeft <= 0 || av.PhaseLeft > 0.5 || !av.Invulnerable {
				t.Fatalf("expected 0.5s pre-reveal ghost view with PhaseLeft<=0.5 & Invulnerable, got %+v", av)
			}
		}
	}
	if !sawGhost {
		t.Fatalf("expected enemy watcher to see 0.5s pre-reveal spectral ghost of WF caster")
	}
	if bot != nil && !w.isHiddenFrom(wf, bot, 9.0) {
		t.Fatalf("expected bots to remain blind to WF phase even in final 0.5s")
	}
}

func TestLobbedProjectileParabolicMetadata(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]

	pID := w.AddPlayer("thrower", "m_2.gif", 3)
	a := w.actors[pID]
	a.MapID, a.X, a.Y = 0, 40.0, 45.0

	w.mu.Lock()
	w.spawnLobbedProjectileEx(z, a, 0, 10.0, 8.0, 2.0, "WC", 1.0, 0, "")
	w.mu.Unlock()

	w.Step(1)
	snap1, _, _ := w.BuildSnapshotFor(1, pID)
	var prog1 float64
	found := false
	for _, pv := range snap1.Projectiles {
		if pv.OwnerID == pID && pv.Lobbed {
			found = true
			prog1 = pv.ArcProgress
			if pv.StartX == 0 || pv.TargetX == 0 || pv.LandRadiusM <= 0 {
				t.Fatalf("expected parabolic lobbed ProjectileView metadata populated, got %+v", pv)
			}
		}
	}
	if !found {
		t.Fatalf("expected lobbed ProjectileView in snapshot")
	}

	for tick := uint64(2); tick <= 8; tick++ {
		w.Step(tick)
	}
	snap2, _, _ := w.BuildSnapshotFor(8, pID)
	for _, pv := range snap2.Projectiles {
		if pv.OwnerID == pID && pv.Lobbed {
			if pv.ArcProgress <= prog1 {
				t.Fatalf("expected ArcProgress to advance monotonically (%.3f -> %.3f)", prog1, pv.ArcProgress)
			}
		}
	}
}
