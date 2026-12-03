package engine

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func loadCombatTestData(t *testing.T) *config.GameData {
	t.Helper()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return gd
}

func newCombatTestDuelWorld(t *testing.T, clubA, clubB int) (*SimWorld, *Actor, *Actor) {
	t.Helper()
	gd := loadCombatTestData(t)
	w := NewSimWorldWithSeed(gd, 424242)
	idA := w.AddPlayer("attacker", "f_0.gif", clubA)
	idB := w.AddPlayer("defender", "m_0.gif", clubB)
	a := w.actors[idA]
	b := w.actors[idB]
	// Position near each other and boost HP so multiple rounds never prematurely kill
	a.X, a.Y = 20, 20
	b.X, b.Y = 21.2, 20
	a.MaxHP, a.HP = 5000, 5000
	b.MaxHP, b.HP = 5000, 5000
	a.MaxSP, a.SP = 1000, 1000
	b.MaxSP, b.SP = 1000, 1000
	a.StanceIdx = 1 // combat
	b.StanceIdx = 1 // combat
	return w, a, b
}

func TestCombatFormulaAndLegacyWJWF(t *testing.T) {
	// 1. Infinite melee penalty vs finite melee (WK Stack -1 vs Stack 40)
	wInf, aInf, bInf := newCombatTestDuelWorld(t, 2, 2)
	aInf.Equipment["weapon"] = &config.ItemSpec{Name: "无限刀", Kind: "WK", Effect: 200, Stack: -1}
	aInf.Proficiencies["WK"] = 80
	outInf := wInf.ResolveCombatHit(aInf, bInf, CombatOpts{WeaponKey: "WK"})

	wFin, aFin, bFin := newCombatTestDuelWorld(t, 2, 2)
	aFin.Equipment["weapon"] = &config.ItemSpec{Name: "有限刀", Kind: "WK", Effect: 200, Stack: 40}
	aFin.Proficiencies["WK"] = 80
	outFin := wFin.ResolveCombatHit(aFin, bFin, CombatOpts{WeaponKey: "WK"})

	if outInf.FinalDmg >= outFin.FinalDmg {
		t.Fatalf("expected infinite-durability melee dmg (%d) < finite melee dmg (%d)", outInf.FinalDmg, outFin.FinalDmg)
	}

	// 2. WJ heavy firearm bonus & 1.5x incoming physical vulnerability while holding WJ
	wJ, aJ, bJ := newCombatTestDuelWorld(t, 4, 2)
	aJ.Equipment["weapon"] = &config.ItemSpec{Name: "重型火箭筒", Kind: "WJ", Effect: 300, Stack: -1}
	aJ.Proficiencies["WG"] = 60
	bJ.MaxHP, bJ.HP = 6000, 6000
	outJ := wJ.ResolveCombatHit(aJ, bJ, CombatOpts{WeaponKey: "WJ"})
	// Bonus alone adds 300*2/3 + min(10000, 6000/3) = 200 + 2000 = 2200
	if outJ.PhysicalDmg < 2200 {
		t.Fatalf("expected WJ heavy bonus to yield PhysicalDmg >= 2200, got %d", outJ.PhysicalDmg)
	}

	// Defender holding WJ takes 1.5x incoming physical damage compared to non-WJ defender
	wNorm, aN, bN := newCombatTestDuelWorld(t, 2, 2)
	wVuln, aV, bV := newCombatTestDuelWorld(t, 2, 4)
	bV.Equipment["weapon"] = &config.ItemSpec{Name: "火箭筒", Kind: "WJ", Effect: 150, Stack: -1}
	outN := wNorm.ResolveCombatHit(aN, bN, CombatOpts{WeaponKey: "WK"})
	outV := wVuln.ResolveCombatHit(aV, bV, CombatOpts{WeaponKey: "WK"})
	if outV.PhysicalDmg <= outN.PhysicalDmg {
		t.Fatalf("expected WJ holder incoming phys dmg (%d) > normal defender (%d)", outV.PhysicalDmg, outN.PhysicalDmg)
	}

	// 3. WF +wepe scaling with WfSpFactor (0.5 vs 1.0)
	wF1, aF1, bF1 := newCombatTestDuelWorld(t, 9, 2)
	aF1.Equipment["weapon"] = &config.ItemSpec{Name: "灵符", Kind: "WF", Effect: 300, Stack: -1}
	outFHalf := wF1.ResolveCombatHit(aF1, bF1, CombatOpts{WeaponKey: "WF", WfSpFactor: 0.5})

	wF2, aF2, bF2 := newCombatTestDuelWorld(t, 9, 2)
	aF2.Equipment["weapon"] = &config.ItemSpec{Name: "灵符", Kind: "WF", Effect: 300, Stack: -1}
	outFFull := wF2.ResolveCombatHit(aF2, bF2, CombatOpts{WeaponKey: "WF", WfSpFactor: 1.0})
	if outFFull.PhysicalDmg <= outFHalf.PhysicalDmg {
		t.Fatalf("expected full-SP WF dmg (%d) > half-SP WF dmg (%d)", outFFull.PhysicalDmg, outFHalf.PhysicalDmg)
	}
}

func TestCombatThreeDrainsDefPierceAndImpact(t *testing.T) {
	// 1. Skill Drain ('+'): sqrt(skill) drops high-skill physical damage massively
	wNo, aNo, bNo := newCombatTestDuelWorld(t, 2, 2)
	aNo.Proficiencies["WK"] = 900
	aNo.Equipment["weapon"] = &config.ItemSpec{Name: "名刀", Kind: "WK", Effect: 150, Stack: 40}
	outNo := wNo.ResolveCombatHit(aNo, bNo, CombatOpts{WeaponKey: "WK"})

	wPlus, aPlus, bPlus := newCombatTestDuelWorld(t, 2, 2)
	aPlus.Proficiencies["WK"] = 900
	aPlus.Equipment["weapon"] = &config.ItemSpec{Name: "名刀", Kind: "WK", Effect: 150, Stack: 40, Flags: []string{"+"}}
	outPlus := wPlus.ResolveCombatHit(aPlus, bPlus, CombatOpts{WeaponKey: "WK"})
	if !outPlus.SkillDrained || outPlus.PhysicalDmg >= outNo.PhysicalDmg/5 {
		t.Fatalf("expected '+' Skill Drain to cut skill 900 -> 30 (dmg %d -> %d)", outNo.PhysicalDmg, outPlus.PhysicalDmg)
	}

	// 2. Soul Drain ('*') clears weapon & accessory flags (cancels elemental attacks)
	wStar, aStar, bStar := newCombatTestDuelWorld(t, 2, 2)
	aStar.Equipment["weapon"] = &config.ItemSpec{Name: "魂抽刀", Kind: "WK", Effect: 150, Stack: 40, Flags: []string{"u", "p", "*"}}
	outStar := wStar.ResolveCombatHit(aStar, bStar, CombatOpts{WeaponKey: "WK"})
	if !outStar.SoulDrained || outStar.ElemDmg != 0 {
		t.Fatalf("expected '*' Soul Drain to strip elemental flags (ElemDmg=%d, drained=%v)", outStar.ElemDmg, outStar.SoulDrained)
	}

	// 3. Mind Drain ('-') clears armor flags (B physical nullify never triggers)
	wMind, aMind, bMind := newCombatTestDuelWorld(t, 2, 2)
	aMind.Equipment["weapon"] = &config.ItemSpec{Name: "破心刀", Kind: "WK", Effect: 150, Stack: 40, Flags: []string{"-"}}
	bMind.Equipment["body"] = &config.ItemSpec{Name: "铁壁甲", Kind: "DB", Effect: 50, Stack: -1, Flags: []string{"B"}}
	for i := 0; i < 10; i++ {
		outM := wMind.ResolveCombatHit(aMind, bMind, CombatOpts{WeaponKey: "WK"})
		if !outM.MindDrained || outM.Nullified {
			t.Fatalf("expected '-' Mind Drain to strip armor 'B' nullify on hit %d", i)
		}
	}

	// 4. Physical Nullify ('B'), Physical Half ('A'/'K'), Pierce ('n'), Impact ('N')
	seenNullify, seenHalf, seenPierce, seenImpact := false, false, false, false
	for i := 0; i < 80; i++ {
		wP, aP, bP := newCombatTestDuelWorld(t, 2, 2)
		wP.rng.Seed(int64(1000 + i))
		aP.Equipment["weapon"] = &config.ItemSpec{Name: "破甲", Kind: "WK", Effect: 150, Stack: 40, Flags: []string{"n", "N"}}
		bP.Equipment["body"] = &config.ItemSpec{Name: "圣盾甲", Kind: "DB", Effect: 200, Stack: -1, Flags: []string{"B"}}
		o := wP.ResolveCombatHit(aP, bP, CombatOpts{WeaponKey: "WK"})
		if o.Nullified && o.PhysicalDmg == 0 {
			seenNullify = true
		}
		if o.Pierced {
			seenPierce = true
		}
		if o.ImpactTriggered {
			seenImpact = true
		}

		wH, aH, bH := newCombatTestDuelWorld(t, 2, 2)
		wH.rng.Seed(int64(2000 + i))
		aH.Equipment["weapon"] = &config.ItemSpec{Name: "普通刀", Kind: "WK", Effect: 150, Stack: 40}
		bH.Equipment["body"] = &config.ItemSpec{Name: "防斩甲", Kind: "DB", Effect: 50, Stack: -1, Flags: []string{"K"}}
		if wH.ResolveCombatHit(aH, bH, CombatOpts{WeaponKey: "WK"}).DefHalved {
			seenHalf = true
		}
	}
	if !seenNullify || !seenHalf || !seenPierce || !seenImpact {
		t.Fatalf("expected B/K/n/N procs across rolls: nullify=%v half=%v pierce=%v impact=%v", seenNullify, seenHalf, seenPierce, seenImpact)
	}
}

func TestCombatElementalAndPermanentAilments(t *testing.T) {
	w, a, b := newCombatTestDuelWorld(t, 2, 2)
	a.Equipment["weapon"] = &config.ItemSpec{
		Name: "全属性魔刃", Kind: "WK", Effect: 360, Stack: 40,
		Flags: []string{"p", "u", "i", "d", "e", "w", "f", "k"},
	}
	a.Proficiencies["WK"] = 300
	seenAilment := false
	for i := 0; i < 20; i++ {
		out := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK"})
		if out.ElemDmg <= 0 {
			t.Fatalf("expected positive elemental damage on hit %d, got %d", i, out.ElemDmg)
		}
		if len(out.InflictedAilments) > 0 || b.Ailments != "" {
			seenAilment = true
		}
	}
	if !seenAilment {
		t.Fatalf("expected at least one permanent elemental ailment inflicted across 20 hits")
	}

	// Attr nullify ('b') collapses elemental damage to len(activeEx) unless 'y' pierces
	seenAttrNull, seenAttrPierce := false, false
	for i := 0; i < 60; i++ {
		wB, aB, bB := newCombatTestDuelWorld(t, 2, 2)
		wB.rng.Seed(int64(5000 + i))
		aB.Equipment["weapon"] = &config.ItemSpec{Name: "炎电刃", Kind: "WK", Effect: 400, Stack: 40, Flags: []string{"u", "e", "y"}}
		aB.Proficiencies["WK"] = 300
		bB.Equipment["body"] = &config.ItemSpec{Name: "属防袍", Kind: "DB", Effect: 50, Stack: -1, Flags: []string{"b"}}
		o := wB.ResolveCombatHit(aB, bB, CombatOpts{WeaponKey: "WK"})
		if o.ExPierced && o.ElemDmg > 2 {
			seenAttrPierce = true
		} else if !o.ExPierced && o.ElemDmg == 2 {
			seenAttrNull = true
		}
	}
	if !seenAttrNull || !seenAttrPierce {
		t.Fatalf("expected 'b' attr nullify (=2) and 'y' attr pierce (>2): null=%v pierce=%v", seenAttrNull, seenAttrPierce)
	}
}

func TestCombatDamageControlAndRecoilVFX(t *testing.T) {
	// 1. Damage Control ('h') caps >= 1950 damage to 1950..2049 and flashes blue shield
	capped := false
	for i := 0; i < 30; i++ {
		w, a, b := newCombatTestDuelWorld(t, 2, 2)
		w.rng.Seed(int64(700 + i))
		a.BaseAtt = 2500
		a.Proficiencies["WK"] = 200
		a.Equipment["weapon"] = &config.ItemSpec{Name: "破军斩", Kind: "WK", Effect: 800, Stack: 40}
		b.Equipment["body"] = &config.ItemSpec{Name: "制御装甲", Kind: "DB", Effect: 20, Stack: -1, Flags: []string{"h"}}
		b.MaxHP, b.HP = 20000, 20000
		out := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK"})
		if out.DamageControlled {
			if out.FinalDmg < 1950 || out.FinalDmg > 2049 {
				t.Fatalf("expected Damage Control cap in [1950, 2049], got %d", out.FinalDmg)
			}
			if b.ShieldFlashLeft <= 0 {
				t.Fatalf("expected defender ShieldFlashLeft > 0 on Damage Control trigger")
			}
			capped = true
			break
		}
	}
	if !capped {
		t.Fatalf("expected Damage Control 'h' to trigger across 30 high-damage rolls")
	}

	// Double Pierce ('n' + 'y') bypasses 'h' Damage Control
	bypassed := false
	for i := 0; i < 200; i++ {
		w, a, b := newCombatTestDuelWorld(t, 2, 2)
		w.rng.Seed(int64(9000 + i))
		a.BaseAtt = 2500
		a.Proficiencies["WK"] = 200
		a.Equipment["weapon"] = &config.ItemSpec{Name: "双穿神兵", Kind: "WK", Effect: 800, Stack: 40, Flags: []string{"n", "y", "u"}}
		b.Equipment["body"] = &config.ItemSpec{Name: "双防制御", Kind: "DB", Effect: 20, Stack: -1, Flags: []string{"h", "B", "b"}}
		b.MaxHP, b.HP = 30000, 30000
		out := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK"})
		if out.Pierced && out.ExPierced {
			if out.DamageControlled || out.FinalDmg < 2500 {
				t.Fatalf("expected n+y double-pierce to bypass 'h' Damage Control, controlled=%v dmg=%d", out.DamageControlled, out.FinalDmg)
			}
			bypassed = true
			break
		}
	}
	if !bypassed {
		t.Fatalf("expected double pierce (n+y) within 200 iterations")
	}

	// 2. High-damage Recoil (>= 1000) without 'H' vs with 'H'
	wNoH, a1, b1 := newCombatTestDuelWorld(t, 2, 2)
	a1.BaseAtt = 1800
	a1.Proficiencies["WK"] = 180
	a1.HP, a1.MaxHP = 1000, 1000
	b1.HP, b1.MaxHP = 20000, 20000
	outNoH := wNoH.ResolveCombatHit(a1, b1, CombatOpts{WeaponKey: "WK"})
	if outNoH.FinalDmg < 1000 || outNoH.RecoilDmg < 500 || a1.RecoilFXKind != "recoil_heavy" || a1.RecoilFXLeft <= 0 {
		t.Fatalf("expected heavy recoil >=500 & recoil_heavy FX without 'H', dmg=%d recoil=%d fx=%q left=%v",
			outNoH.FinalDmg, outNoH.RecoilDmg, a1.RecoilFXKind, a1.RecoilFXLeft)
	}

	wWithH, a2, b2 := newCombatTestDuelWorld(t, 2, 2)
	a2.BaseAtt = 1800
	a2.Proficiencies["WK"] = 180
	a2.HP, a2.MaxHP = 1000, 1000
	a2.Equipment["body"] = &config.ItemSpec{Name: "HP制御服", Kind: "DB", Effect: 20, Stack: -1, Flags: []string{"H"}}
	b2.HP, b2.MaxHP = 20000, 20000
	outH := wWithH.ResolveCombatHit(a2, b2, CombatOpts{WeaponKey: "WK"})
	if outH.FinalDmg < 1000 || outH.RecoilDmg >= outNoH.RecoilDmg/5 || a2.RecoilFXKind != "recoil_light" {
		t.Fatalf("expected 'H' HP control to cut recoil ~1/10 with recoil_light FX, noH=%d withH=%d fx=%q",
			outNoH.RecoilDmg, outH.RecoilDmg, a2.RecoilFXKind)
	}
}

func TestCombatDurabilityReloadGunButtAndArmor(t *testing.T) {
	// 1. Empty WK swing consumes 0 durability; hit wears finite WK and eventually breaks to WN
	gd := loadCombatTestData(t)
	w := NewSimWorldWithSeed(gd, 777)
	pID := w.AddPlayer("blade", "f_0.gif", 2)
	p := w.actors[pID]
	p.X, p.Y = 30, 30
	p.Equipment["weapon"] = &config.ItemSpec{Name: "脆铁刀", Kind: "WK", Effect: 120, Stack: 3}
	for tick := 1; tick <= 60; tick += 15 {
		w.SetInput(pID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
		for s := 0; s < 15; s++ {
			w.Step(uint64(tick + s))
		}
	}
	if p.Equipment["weapon"].Stack != 3 {
		t.Fatalf("expected empty melee swings to consume 0 durability, got Stack=%d", p.Equipment["weapon"].Stack)
	}

	// Place dummy target in range and hit until Stack breaks -> WN
	dID := w.AddPlayer("dummy", "m_0.gif", 1)
	d := w.actors[dID]
	d.X, d.Y = 31.2, 30
	d.MaxHP, d.HP = 50000, 50000
	for i := 0; i < 30 && p.Equipment["weapon"].Kind != "WN"; i++ {
		w.ResolveCombatHit(p, d, CombatOpts{WeaponKey: "WK", AllowMeleeWear: true})
	}
	if p.Equipment["weapon"].Kind != "WN" {
		t.Fatalf("expected finite WK durability 3 to break into WN after hits, got %+v", p.Equipment["weapon"])
	}

	// 2. WG reload consumes matching GB ammo directly into weapon.Stack (12 cap) & slows speed by 30%; zero ammo triggers gun-butt ('gunbutt' slash FX)
	wG := NewSimWorldWithSeed(gd, 888)
	gID := wG.AddPlayer("gunner", "f_4.gif", 4)
	g := wG.actors[gID]
	g.Inventory = []config.ItemSpec{{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 4}}
	g.Equipment["weapon"] = &config.ItemSpec{Name: "★M92F手枪★", Kind: "WG", Effect: 54, Stack: 1}
	wG.syncActorGunStateLocked(g)
	// Click ammo slot 2 (index 0) -> starts reload -> 30% movement slow
	wG.UseBagSlot(gID, 2)
	if g.ReloadLeft <= 0 {
		t.Fatalf("expected clicking GB ammo slot to start reload")
	}
	wG.SetInput(gID, protocol.InputFrame{MoveX: 1})
	wG.Step(1)
	reloadSpeed := g.CurrentSpeed
	expectedReloadSpeed := gd.Clubs.BaseMoveSpeedMps * 0.70
	if math.Abs(reloadSpeed-expectedReloadSpeed) > 0.1 {
		t.Fatalf("expected 30%% reload slow (~%.2f m/s), got %.2f m/s", expectedReloadSpeed, reloadSpeed)
	}
	for tick := 2; tick <= 70; tick++ {
		wG.Step(uint64(tick))
	}
	if g.MagAmmo != 5 || g.Equipment["weapon"].Stack != 5 || g.MagMax != 12 || len(g.Inventory) != 0 {
		t.Fatalf("expected reloading 1+4 rounds to reach MagAmmo/Stack=5/12 and consume empty GB slot, mag=%d/%d wepStack=%d inv=%+v",
			g.MagAmmo, g.MagMax, g.Equipment["weapon"].Stack, g.Inventory)
	}

	// Empty mag (-1/$nosta or 0) & 0 ammo -> gun-butt strike emits SlashFX Kind="gunbutt"
	g.Equipment["weapon"].Stack = -1
	wG.syncActorGunStateLocked(g)
	g.AttackCD = 0
	wG.SetInput(gID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wG.Step(71)
	snapG, _, _ := wG.BuildSnapshotFor(71, gID)
	foundGunButt := false
	for _, s := range snapG.Slashes {
		if s.OwnerID == gID && s.Kind == "gunbutt" {
			foundGunButt = true
			break
		}
	}
	if !foundGunButt || !snapG.Self.GunButtReady {
		t.Fatalf("expected empty-mag zero-ammo WG attack to trigger gunbutt slash & GunButtReady=true, found=%v ready=%v", foundGunButt, snapG.Self.GunButtReady)
	}

	// 3. Defender armor absorbs durability loss before part injury
	wA, aA, bA := newCombatTestDuelWorld(t, 2, 2)
	bA.Equipment["body"] = &config.ItemSpec{Name: "皮甲", Kind: "DB", Effect: 20, Stack: 2}
	bA.Equipment["head"] = &config.ItemSpec{Name: "头盔", Kind: "DH", Effect: 20, Stack: 2}
	bA.Equipment["arm"] = &config.ItemSpec{Name: "护腕", Kind: "DA", Effect: 20, Stack: 2}
	bA.Equipment["foot"] = &config.ItemSpec{Name: "战靴", Kind: "DF", Effect: 20, Stack: 2}
	armorDamaged := false
	for i := 0; i < 30; i++ {
		o := wA.ResolveCombatHit(aA, bA, CombatOpts{WeaponKey: "WK"})
		if o.ArmorDamagedSlot != "" {
			armorDamaged = true
			break
		}
	}
	if !armorDamaged {
		t.Fatalf("expected armor durability absorption on injury roll")
	}
}

func TestCombatSPDrainHealStanceHitRatioAndGrowth(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorldWithSeed(gd, 555)
	pID := w.AddPlayer("walker", "f_0.gif", 2)
	p := w.actors[pID]

	// 1. Healthy walk costs 0 SP
	w.SetInput(pID, protocol.InputFrame{MoveX: 1})
	for i := 1; i <= 30; i++ {
		w.Step(uint64(i))
	}
	if p.SP != p.MaxSP {
		t.Fatalf("expected healthy walk to consume 0 SP, got %d/%d", p.SP, p.MaxSP)
	}

	// 2. Injured walk drains SP
	p.Injuries = "f"
	for i := 31; i <= 60; i++ {
		w.Step(uint64(i))
	}
	if p.SP >= p.MaxSP-5 {
		t.Fatalf("expected injured walk to drain SP, got %d/%d", p.SP, p.MaxSP)
	}

	// 3. Heal stance regenerates 1%/s ONLY when stationary & not hit, with lowered vision
	p.HP = 200
	p.SP = 200
	p.Injuries = ""
	for p.StanceIdx != 3 { // cycle to "heal"
		w.CycleStance(pID)
	}
	// Moving in heal stance: NO regen
	w.SetInput(pID, protocol.InputFrame{MoveX: 1})
	for i := 61; i <= 95; i++ {
		w.Step(uint64(i))
	}
	if p.HP != 200 || p.SP != 200 {
		t.Fatalf("expected NO heal-stance regen while moving, hp=%d sp=%d", p.HP, p.SP)
	}
	// Stationary in heal stance for > 1.0s: restores 1% = 4 HP & 4 SP per sec
	w.SetInput(pID, protocol.InputFrame{})
	for i := 96; i <= 135; i++ {
		w.Step(uint64(i))
	}
	if p.HP < 204 || p.SP < 204 {
		t.Fatalf("expected stationary heal stance 1%%/s regen (+4 HP/+4 SP), got hp=%d sp=%d", p.HP, p.SP)
	}
	snapH, _, _ := w.BuildSnapshotFor(135, pID)
	if snapH.Self.EnemyVisionM > 5.0 {
		t.Fatalf("expected reduced enemyVisionM (4.5m) in heal stance, got %v", snapH.Self.EnemyVisionM)
	}

	// 4. HitRatio scales with proficiency
	lowRatio := w.ComputeHitRatio(p, "WK")
	p.Proficiencies["WK"] = 600
	highRatio := w.ComputeHitRatio(p, "WK")
	if highRatio <= lowRatio {
		t.Fatalf("expected higher WK proficiency to improve hitRatio (%v -> %v)", lowRatio, highRatio)
	}

	// 5. 'r' Multi-Hit burst queues follow-up strikes & EXP level-up
	wM, aM, bM := newCombatTestDuelWorld(t, 2, 2)
	aM.Equipment["weapon"] = &config.ItemSpec{Name: "连击太刀", Kind: "WK", Effect: 120, Stack: 40, Flags: []string{"r"}}
	aM.Proficiencies["WK"] = 400
	bM.MaxHP, bM.HP = 20000, 20000
	wM.SetInput(aM.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wM.Step(1)
	if aM.PendingBurstHits <= 0 {
		t.Fatalf("expected 'r' multi-hit weapon to queue PendingBurstHits > 0")
	}
	hpAfterFirst := bM.HP
	for tick := 2; tick <= 25; tick++ {
		wM.SetInput(aM.ID, protocol.InputFrame{AimYaw: 0})
		wM.Step(uint64(tick))
	}
	if bM.HP >= hpAfterFirst || aM.PendingBurstHits != 0 {
		t.Fatalf("expected burst follow-ups to deal additional damage (%d -> %d) and drain queue (%d)", hpAfterFirst, bM.HP, aM.PendingBurstHits)
	}

	// 6. EXP level up & HighDamage record
	lvlBefore := aM.Level
	aM.BaseAtt = 2000
	outHigh := wM.ResolveCombatHit(aM, bM, CombatOpts{WeaponKey: "WK"})
	if wM.Match.HighDamage < outHigh.FinalDmg || !strings.Contains(outHigh.SummaryLog, "伤害") {
		t.Fatalf("expected HighDamage updated and detailed SummaryLog generated: high=%d log=%q", wM.Match.HighDamage, outHigh.SummaryLog)
	}
	aM.Exp += 50
	wM.checkLevelUpLocked(aM)
	if aM.Level <= lvlBefore || aM.SkillPoints <= 5 {
		t.Fatalf("expected EXP threshold to trigger level up (%d->%d) and grant skill points", lvlBefore, aM.Level)
	}
}

func TestUnequipSlotAndSnapshotItemMetadata(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorldWithSeed(gd, 909)
	pID := w.AddPlayer("meta_tester", "f_0.gif", 2)
	eID := w.AddPlayer("enemy_viewer", "m_0.gif", 1)

	p := w.actors[pID]
	p.X, p.Y = 30, 30
	w.actors[eID].X, w.actors[eID].Y = 32, 30
	p.Equipment["weapon"] = &config.ItemSpec{Name: "烈焰连刀", Kind: "WK", Effect: 240, Stack: 32, Flags: []string{"u", "r"}}
	p.Equipment["body"] = &config.ItemSpec{Name: "制御战甲", Kind: "DB", Effect: 180, Stack: 20, Flags: []string{"h", "B"}}
	p.Inventory = []config.ItemSpec{
		{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 12, Flags: []string{"u"}},
	}

	snapSelf, _, ok := w.BuildSnapshotFor(1, pID)
	if !ok {
		t.Fatalf("BuildSnapshotFor pID failed")
	}
	if snapSelf.Self.WeaponEffect != 240 || snapSelf.Self.WeaponStack != 32 || len(snapSelf.Self.WeaponFlags) != 2 {
		t.Fatalf("unexpected Self weapon metadata: eff=%d stack=%d flags=%v", snapSelf.Self.WeaponEffect, snapSelf.Self.WeaponStack, snapSelf.Self.WeaponFlags)
	}
	var bodySlot *protocol.EquipSlotView
	for i := range snapSelf.Self.Equipment {
		if snapSelf.Self.Equipment[i].Slot == "body" {
			bodySlot = &snapSelf.Self.Equipment[i]
			break
		}
	}
	if bodySlot == nil || len(bodySlot.Flags) != 2 || bodySlot.Effect != 180 || bodySlot.Stack != 20 {
		t.Fatalf("expected body slot metadata with flags, got %+v", bodySlot)
	}
	if len(snapSelf.Inventory) != 1 || len(snapSelf.Inventory[0].Flags) != 1 {
		t.Fatalf("expected bag item Flags preserved, got %+v", snapSelf.Inventory)
	}

	// Ensure enemy view does NOT leak Self-only numeric WeaponEffect / WeaponStack / WeaponFlags
	snapEnemy, _, _ := w.BuildSnapshotFor(2, eID)
	var seenP *protocol.ActorView
	for i := range snapEnemy.Actors {
		if snapEnemy.Actors[i].ID == pID {
			seenP = &snapEnemy.Actors[i]
			break
		}
	}
	if seenP == nil {
		t.Fatalf("expected enemy_viewer to see meta_tester")
	}
	if seenP.WeaponEffect != 0 || seenP.WeaponStack != 0 || len(seenP.WeaponFlags) != 0 {
		t.Fatalf("enemy ActorView leaked Self weapon numeric stats: eff=%d stack=%d flags=%v", seenP.WeaponEffect, seenP.WeaponStack, seenP.WeaponFlags)
	}

	// Unequip body armor -> moves to bag, clears body slot
	w.UnequipSlot(pID, "body")
	pCopy, _ := w.GetActorCopy(pID)
	if pCopy.Equipment["body"] != nil || len(pCopy.Inventory) != 2 || pCopy.Inventory[1].Name != "制御战甲" {
		t.Fatalf("expected body armor unequipped into bag, body=%+v inv=%+v", pCopy.Equipment["body"], pCopy.Inventory)
	}

	// Unequip weapon -> moves to bag, sets WN 空手
	w.UnequipSlot(pID, "weapon")
	pCopy, _ = w.GetActorCopy(pID)
	if pCopy.Equipment["weapon"] == nil || pCopy.Equipment["weapon"].Kind != "WN" || len(pCopy.Inventory) != 3 || pCopy.Inventory[2].Name != "烈焰连刀" {
		t.Fatalf("expected weapon unequipped into bag & reset to WN, wep=%+v inv=%+v", pCopy.Equipment["weapon"], pCopy.Inventory)
	}

	// Full 6-slot bag refuses unequip cleanly without losing equipment
	p.Equipment["head"] = &config.ItemSpec{Name: "铁盔", Kind: "DH", Effect: 50, Stack: 10}
	for len(p.Inventory) < MaxBagSlots {
		p.Inventory = append(p.Inventory, config.ItemSpec{Name: "面包", Kind: "HH", Effect: 100, Stack: 1})
	}
	w.UnequipSlot(pID, "head")
	pCopy, _ = w.GetActorCopy(pID)
	if pCopy.Equipment["head"] == nil || pCopy.Equipment["head"].Name != "铁盔" || len(pCopy.Inventory) != MaxBagSlots {
		t.Fatalf("expected full bag to refuse unequip cleanly, head=%+v len=%d", pCopy.Equipment["head"], len(pCopy.Inventory))
	}
}

func TestNpcFullLoadFullDropsLegacyExpAndProficiency(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorldWithSeed(gd, 12345)

	// 1. Verify 0禁 minion (Type 90) loaded FULL 6 equipment slots + FULL real inventory (no fake stubs)
	var sampleMinion *Actor
	for _, a := range w.actors {
		if a.IsBot && a.NpcType == 90 {
			sampleMinion = a
			break
		}
	}
	if sampleMinion == nil {
		t.Fatalf("expected at least 1 Type 90 minion spawned at 0禁")
	}
	for _, slot := range []string{"weapon", "body", "head", "arm", "foot", "accessory"} {
		if sampleMinion.Equipment[slot] == nil || sampleMinion.Equipment[slot].Name == "" {
			t.Fatalf("expected Type 90 minion %s to load real slot %q from npcs.json, got %+v", sampleMinion.Name, slot, sampleMinion.Equipment[slot])
		}
	}
	if len(sampleMinion.Inventory) < 3 {
		t.Fatalf("expected Type 90 minion full inventory loaded from npcs.json (>=3 items), got %+v", sampleMinion.Inventory)
	}
	if sampleMinion.Money != 380 {
		t.Fatalf("expected Type 90 minion real money=380 from npcs.json, got %d", sampleMinion.Money)
	}

	// Verify 2禁 boss (Type 5 杏仁豆腐) also loads flagged armor & full inventory
	w.AdvanceRestrictionStage(0)
	w.AdvanceRestrictionStage(0)
	var tofu *Actor
	for _, a := range w.actors {
		if a.IsBot && a.NpcType == 5 {
			tofu = a
			break
		}
	}
	if tofu == nil {
		t.Fatalf("expected Type 5 杏仁豆腐 spawned at 2禁")
	}
	if tofu.Equipment["body"] == nil || !hasFlagToken(tofu.Equipment["body"].Flags, "A") {
		t.Fatalf("expected Type 5 body armor with 'A' flag loaded, got %+v", tofu.Equipment["body"])
	}
	if len(tofu.Inventory) < 2 {
		t.Fatalf("expected Type 5 full inventory loaded (>=2 items), got %+v", tofu.Inventory)
	}

	// 2. Proficiency increment per weapon category on hit ONLY (no EXP before kill, no direct kill money)
	pID := w.AddPlayer("hunter", "f_0.gif", 2) // starts Level 0, Exp 0, Money 1200, SkillPoints 5
	p := w.actors[pID]
	if p.Level != 0 || p.Exp != 0 {
		t.Fatalf("expected legacy starter Level=0 Exp=0, got Lv.%d Exp=%d", p.Level, p.Exp)
	}
	if got := w.expToNextLevel(0); got != 9 {
		t.Fatalf("expected legacy upexp(0)=9, got %d", got)
	}

	// Make a cloned isolated dummy NPC on Map 0 with real equipment + inventory
	dummy := sampleMinion
	p.MapID = dummy.MapID
	p.X, p.Y = dummy.X-1.0, dummy.Y
	dummy.HP = 5000
	dummy.MaxHP = 5000

	wkBefore := p.Proficiencies["WK"]
	wpBefore := p.Proficiencies["WP"]
	wgBefore := p.Proficiencies["WG"]
	moneyBefore := p.Money

	w.ResolveCombatHit(p, dummy, CombatOpts{WeaponKey: "WK"})
	if p.Proficiencies["WK"] != wkBefore+1 || p.Exp != 3 || p.Money != moneyBefore {
		t.Fatalf("expected non-lethal WK hit to grant legacy hit EXP=3 & WK+1 (%d->%d), Exp=%d, Money=%d->%d",
			wkBefore, p.Proficiencies["WK"], p.Exp, moneyBefore, p.Money)
	}

	// Subsequent hits against the same target within 1.5s are throttled (no EXP spam)
	p.Equipment["weapon"] = &config.ItemSpec{Name: "测试棍", Kind: "WP", Effect: 100, Stack: 40}
	w.ResolveCombatHit(p, dummy, CombatOpts{WeaponKey: "WP"})
	if p.Proficiencies["WP"] != wpBefore+1 || p.Exp != 3 {
		t.Fatalf("expected WP hit to increment Proficiencies[WP] %d -> %d and keep Exp throttled at 3 (got %d)", wpBefore, p.Proficiencies["WP"], p.Exp)
	}

	p.Equipment["weapon"] = &config.ItemSpec{Name: "测试枪", Kind: "WG", Effect: 100, Stack: -1}
	w.ResolveCombatHit(p, dummy, CombatOpts{WeaponKey: "WG"})
	if p.Proficiencies["WG"] != wgBefore+1 {
		t.Fatalf("expected WG hit to increment Proficiencies[WG] %d -> %d", wgBefore, p.Proficiencies["WG"])
	}

	// 3. Kill Lv.10 dummy -> awards legacy EXP = round((10-0)/3) = 3, NO direct money/skillpoint bonus,
	//    and spawns Corpse holding dummy.Money + ALL equipped slots + ALL inventory items!
	expectedDropCount := len(dummy.Inventory)
	for _, slot := range []string{"weapon", "body", "head", "arm", "foot", "accessory"} {
		if dummy.Equipment[slot] != nil && dummy.Equipment[slot].Name != "" {
			expectedDropCount++
		}
	}
	dummy.HP = 1
	p.BaseAtt = 2000
	spPtsBeforeKill := p.SkillPoints
	_, _, _ = w.BuildSnapshotFor(10, pID)
	outKill := w.ResolveCombatHit(p, dummy, CombatOpts{WeaponKey: "WG"})
	if outKill.Skipped || dummy.Alive {
		t.Fatalf("expected fatal hit to kill dummy NPC")
	}
	_, killLogs, _ := w.BuildSnapshotFor(11, pID)
	sawBroadcastKill, sawCombatKill := false, false
	for _, lg := range killLogs {
		if lg.Channel == "broadcast" && strings.Contains(lg.Text, "【击杀播报】") {
			sawBroadcastKill = true
		}
		if lg.Channel == "combat" && strings.Contains(lg.Text, "击败 ") {
			sawCombatKill = true
		}
	}
	if !sawBroadcastKill || !sawCombatKill {
		t.Fatalf("expected kill broadcast (global) and personal combat log separated: broadcast=%v combat=%v logs=%+v", sawBroadcastKill, sawCombatKill, killLogs)
	}
	if p.Money != moneyBefore {
		t.Fatalf("expected NO direct money granted on NPC kill (%d -> %d)", moneyBefore, p.Money)
	}
	if p.SkillPoints != spPtsBeforeKill {
		t.Fatalf("expected NO direct skillpoint granted without level-up (%d -> %d)", spPtsBeforeKill, p.SkillPoints)
	}
	if p.Exp != 3 {
		t.Fatalf("expected legacy kill EXP round((10-0)/3)=3, got %d", p.Exp)
	}

	z := w.zones[dummy.MapID]
	var killedCorpse *Corpse
	for _, cp := range z.Corpses {
		if cp.Name == dummy.Name {
			killedCorpse = cp
			break
		}
	}
	if killedCorpse == nil {
		t.Fatalf("expected Corpse spawned for killed NPC %s", dummy.Name)
	}
	if killedCorpse.Money != dummy.Money {
		t.Fatalf("expected Corpse.Money=%d matching NPC real money, got %d", dummy.Money, killedCorpse.Money)
	}
	if len(killedCorpse.Items) != expectedDropCount {
		t.Fatalf("expected Corpse.Items full array count=%d (all equips + full bag), got %d (%+v)", expectedDropCount, len(killedCorpse.Items), killedCorpse.Items)
	}

	// Verify 杏仁豆腐 flagged armor drops cleanly with Flags preserved
	tofu.HP = 1
	p.MapID = tofu.MapID
	w.ResolveCombatHit(p, tofu, CombatOpts{WeaponKey: "WG"})
	var tofuCorpse *Corpse
	for _, cp := range w.zones[tofu.MapID].Corpses {
		if cp.Name == tofu.Name {
			tofuCorpse = cp
			break
		}
	}
	if tofuCorpse == nil {
		t.Fatalf("expected Type 5 corpse spawned")
	}
	foundFlaggedBody := false
	for _, it := range tofuCorpse.Items {
		if it.Name == tofu.Equipment["body"].Name && hasFlagToken(it.Flags, "A") {
			foundFlaggedBody = true
			break
		}
	}
	if !foundFlaggedBody {
		t.Fatalf("expected corpse to drop NPC equipped armor with flags preserved, got %+v", tofuCorpse.Items)
	}

	// 4. Killing high-level target (Lv.33 tofu -> Exp += 11 -> total 14 >= 9 -> Lv.0 -> Lv.1) triggers legacy lvlup_rev!
	if p.Level < 1 || p.SkillPoints <= spPtsBeforeKill {
		t.Fatalf("expected cumulative Exp >= 9 to trigger legacy level up (Lv=%d Exp=%d SkillPts=%d)", p.Level, p.Exp, p.SkillPoints)
	}

	// 5. Experience Drug ('ME') grants legacy round(baseexp*2*(effect/10)) + rand(0..5) EXP and levels up
	p.Exp = 0
	p.Level = 1
	lvlBeforeDrug := p.Level
	p.Inventory = []config.ItemSpec{{Name: "经验药水", Kind: "ME", Effect: 15, Stack: 1}}
	p.Channel = ChannelState{Active: true, Kind: "consume", Slot: 2, TotalSec: 0.5, LeftSec: 0}
	w.finishChannel(p)
	if p.Level <= lvlBeforeDrug || p.Exp < 27 {
		t.Fatalf("expected ME exp drug (Effect=15 -> >=27 exp) to grant EXP and level up Lv.%d->Lv.%d (Exp=%d)", lvlBeforeDrug, p.Level, p.Exp)
	}
}

func TestTeleportAntiCampAndPhaseAggroClear(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorld(gd)

	// 1. Provoke a Map 0 bot and verify wf_phase ('虚化飘飞') wipes ALL aggro immediately and permanently
	pID := w.AddPlayer("phaser", "f_11.gif", 9) // Club 9 WF
	p := w.actors[pID]
	var bot *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			bot = a
			break
		}
	}
	if bot == nil {
		t.Fatalf("expected at least one bot on Map 0")
	}
	p.X = WrapCoord(bot.X-1.5, MapSize)
	p.Y = bot.Y
	w.SetInput(pID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(1)
	if bot.NPC == nil || bot.NPC.AggroTargetID != pID {
		t.Fatalf("expected bot %d to aggro player %d after hit, got %+v", bot.ID, pID, bot.NPC)
	}

	// Activate wf_phase (0.35s windup -> 3.0s PhaseLeft > 0)
	w.SetInput(pID, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap})
	for i := 2; i <= 20; i++ {
		w.Step(uint64(i))
	}
	if p.PhaseLeft <= 0 {
		t.Fatalf("expected PhaseLeft > 0, got %v", p.PhaseLeft)
	}
	if bot.NPC.AggroTargetID != 0 || bot.NPC.AggroTimer != 0 {
		t.Fatalf("expected wf_phase to drop all NPC aggro, got target=%d timer=%v", bot.NPC.AggroTargetID, bot.NPC.AggroTimer)
	}

	// Attempting to attack or cast active while phased ('虚化飘飞') MUST be blocked
	botHPBeforePhaseAtk := bot.HP
	p.X = WrapCoord(bot.X-1.5, MapSize)
	p.Y = bot.Y
	w.SetInput(pID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack | protocol.ActionActive})
	w.Step(21)
	playerProj := 0
	for _, pr := range w.zones[0].Projectiles {
		if pr.OwnerID == pID {
			playerProj++
		}
	}
	playerSlash := 0
	for _, sl := range w.zones[0].Slashes {
		if sl.OwnerID == pID {
			playerSlash++
		}
	}
	if bot.HP != botHPBeforePhaseAtk || playerProj != 0 || playerSlash != 0 {
		t.Fatalf("expected attacks/actives blocked while wf_phase active, botHP=%d/%d playerProj=%d playerSlash=%d",
			bot.HP, botHPBeforePhaseAtk, playerProj, playerSlash)
	}

	// Keep > passiveR (6.5m away) and wait until PhaseLeft ends: bot must NOT resume stale aggro!
	p.X = WrapCoord(bot.X-6.5, MapSize)
	p.Y = bot.Y
	for i := 22; i <= 140; i++ {
		w.SetInput(pID, protocol.InputFrame{})
		w.Step(uint64(i))
	}
	if bot.NPC.AggroTargetID != 0 {
		t.Fatalf("expected bot NOT to remember cleared aggro after phase fades, got target=%d", bot.NPC.AggroTargetID)
	}

	// 2. Pack an initially open targetMap center (45,45) with bots and verify Teleport lands far away + NPCs ignore landing ghost
	var targetMap int
	for _, mid := range w.ActiveMapIDs() {
		if mid != 0 && w.zones[mid] != nil && !w.zones[mid].Meta.Restricted {
			targetMap = mid
			break
		}
	}
	if targetMap == 0 {
		t.Fatalf("expected an initially open non-0 map, got %v", w.ActiveMapIDs())
	}
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == targetMap {
			a.X, a.Y = MapCenter, MapCenter
		}
	}
	w.StartTeleport(pID, targetMap)
	sawGhost := false
	for i := 141; i <= 240; i++ {
		w.SetInput(pID, protocol.InputFrame{})
		w.Step(uint64(i))
		if p.TeleportActive && p.TeleportLeft <= 2.0 {
			sawGhost = true
			dCenter := math.Hypot(WrapDelta(p.X-MapCenter, MapSize), WrapDelta(p.Y-MapCenter, MapSize))
			if dCenter < 10.0 {
				t.Fatalf("expected anti-camp teleport spawn away from cramped center (45,45), landed at (%.2f, %.2f) dist=%.2f",
					p.X, p.Y, dCenter)
			}
			for _, a := range w.actors {
				if a.IsBot && a.Alive && a.MapID == targetMap && a.NPC != nil && a.NPC.AggroTargetID == pID {
					t.Fatalf("expected NPC %d NOT to lock aggro onto teleporting/ghost player", a.ID)
				}
			}
		}
	}
	if !sawGhost || p.MapID != targetMap {
		t.Fatalf("expected completed teleport into map %d, sawGhost=%v map=%d", targetMap, sawGhost, p.MapID)
	}
}

func TestQuickModeMapFixedItemsAndStageFiltering(t *testing.T) {
	gd := loadCombatTestData(t)

	// Verify map 21 (圣Gradius学园) NEVER picks empty Branch 1, ALWAYS spawns Stage-0 items (e.g. 5x 『风魔激光刃』),
	// and NEVER leaks Stage-1/2 items (e.g. Effect 1146 lasers / Stage 1『奥丁巨核装备』) into Stage 0 chests.
	testedMap21 := 0
	for s := 0; s < 40 && testedMap21 < 8; s++ {
		w := NewSimWorldWithMode(gd, int64(5000+s*17), "quick")
		z21 := w.zones[21]
		if z21 == nil {
			continue
		}
		testedMap21++
		if z21.Meta.BranchIdx != 0 {
			t.Fatalf("map 21 should stay on Branch 0 (empty branch 1 placeholder), got branch %d", z21.Meta.BranchIdx)
		}
		fumaChestCount := 0
		hasDoor := false
		for _, ch := range z21.Chests {
			for _, it := range ch.Items {
				if it.Name == "『风魔激光刃』" {
					fumaChestCount++
				}
				if it.Name == "『传说中的旋风激光』" || it.Name == "『传说中的穿刺激光』" || it.Name == "『奥丁巨核装备』" {
					t.Fatalf("stage 1/2 item %q leaked into Stage 0 chest on map 21", it.Name)
				}
			}
		}
		for _, gi := range z21.Items {
			if gi.Item.Name == "『风魔激光刃』" {
				t.Fatalf("expected map-fixed 『风魔激光刃』 to stay inside chests, found on ground")
			}
		}
		if fumaChestCount != 5 {
			t.Fatalf("seed %d map 21 expected 5 Stage-0 『风魔激光刃』 inside chests, got %d", 5000+s*17, fumaChestCount)
		}
		if len(z21.Items) < 50 {
			t.Fatalf("expected map_99 random items scattered on ground in map 21, got only %d", len(z21.Items))
		}
		if z0 := w.zones[0]; z0 != nil {
			for _, ch := range z0.Chests {
				for _, it := range ch.Items {
					if it.Name == "→【神器任意门】←" {
						hasDoor = true
					}
				}
			}
			if !hasDoor {
				t.Fatalf("expected Map 0 Stage-0 spawnTier=chest item →【神器任意门】← in chest")
			}
		}
	}
	if testedMap21 < 4 {
		t.Fatalf("expected map 21 drawn across seeds, got %d samples", testedMap21)
	}
}

func TestNpcAIProfilesAttackRatesAndBushStealth(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorldWithSeed(gd, 9021)

	// 1. Verify 4 AI archetypes & tier attack speed ratios
	cases := []struct {
		npcType  int
		tier     string
		wantArch string
		wantRate float64
	}{
		{92, "minion", "guard", 0.20},
		{90, "minion", "patrol", 0.20},
		{2, "hologram", "skirmisher", 0.33},
		{11, "artisan", "skirmisher", 0.33},
		{5, "artisan", "hunter", 0.40},
		{6, "boss", "hunter", 0.40},
		{14, "boss", "hunter", 0.50},
	}
	for _, tc := range cases {
		probe := &Actor{IsBot: true, NpcType: tc.npcType, Tier: tc.tier}
		if got := npcAIArchetype(probe); got != tc.wantArch {
			t.Fatalf("npcType=%d tier=%s expected arch %s, got %s", tc.npcType, tc.tier, tc.wantArch, got)
		}
		if got := npcAttackSpeedMult(probe); math.Abs(got-tc.wantRate) > 1e-6 {
			t.Fatalf("npcType=%d tier=%s expected attackRate %v, got %v", tc.npcType, tc.tier, tc.wantRate, got)
		}
	}

	// Verify spawned NPCs do not share identical initial patrol angle
	angles := map[float64]bool{}
	botCount := 0
	for _, a := range w.actors {
		if a.IsBot && a.Alive {
			botCount++
			angles[math.Round(a.BotPatrolAngle*1000)] = true
		}
	}
	if botCount < 3 || len(angles) < 3 {
		t.Fatalf("expected >=3 distinct staggered BotPatrolAngle values across bots, got count=%d distinct=%d", botCount, len(angles))
	}

	// Verify actual scaled cadence & AttackCD on a 20% minion vs 100% player
	var sampleMinion *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 && a.NpcType == 90 {
			sampleMinion = a
			break
		}
	}
	if sampleMinion == nil {
		t.Fatalf("expected live Type 90 minion on Map 0")
	}
	pID := w.AddPlayer("bush_tester", "f_0.gif", 2)
	p := w.actors[pID]
	p.MapID = 0
	// Place player 1.5m from minion and trigger one minion attack
	sampleMinion.X, sampleMinion.Y = 30.0, 30.0
	sampleMinion.NPC.HomeX, sampleMinion.NPC.HomeY = 30.0, 30.0
	sampleMinion.BotThinkTimer = 0
	sampleMinion.AttackCD = 0
	p.X, p.Y = 31.5, 30.0
	w.driveBot(sampleMinion)
	w.stepActor(sampleMinion)
	if sampleMinion.BotThinkTimer < 6.5 {
		t.Fatalf("expected 20%% speed minion BotThinkTimer scaled (~6.75s), got %v", sampleMinion.BotThinkTimer)
	}
	if sampleMinion.AttackCD < 1.2 {
		t.Fatalf("expected 20%% speed minion AttackCD scaled by 5x, got %v", sampleMinion.AttackCD)
	}

	// 2. Bush stealth hides target from external viewer/NPC, breaks NPC aggro, yet visible in same bush
	// m0_bush_n is {X: 42, Y: 12, W: 6, H: 4.5}
	eID := w.AddPlayer("bush_watcher", "f_1.gif", 4)
	watcher := w.actors[eID]
	watcher.MapID = 0

	// Put bush_tester inside m0_bush_n; watcher outside m0_bush_n (3.5m away)
	p.X, p.Y = 44.0, 14.0
	watcher.X, watcher.Y = 44.0, 17.5
	snapSelf, _, _ := w.BuildSnapshotFor(10, pID)
	if !snapSelf.Self.Stealth {
		t.Fatalf("expected actor inside bush to have Self.Stealth=true")
	}
	snapOut, _, _ := w.BuildSnapshotFor(10, eID)
	for _, av := range snapOut.Actors {
		if av.ID == pID {
			t.Fatalf("expected actor inside bush to be invisible to viewer outside bush")
		}
	}

	// Move NPC aggro check while player is inside bush and NPC is outside
	sampleMinion.X, sampleMinion.Y = 44.0, 18.0
	sampleMinion.NPC.AggroTargetID = pID
	sampleMinion.NPC.AggroTimer = 5.0
	w.driveBot(sampleMinion)
	if sampleMinion.NPC.AggroTargetID != 0 {
		t.Fatalf("expected external NPC aggro to drop when target hides inside bush, got target=%d", sampleMinion.NPC.AggroTargetID)
	}

	// Move watcher inside SAME bush -> target becomes visible
	watcher.X, watcher.Y = 45.0, 14.5
	snapIn, _, _ := w.BuildSnapshotFor(11, eID)
	seenInside := false
	for _, av := range snapIn.Actors {
		if av.ID == pID {
			seenInside = true
		}
	}
	if !seenInside {
		t.Fatalf("expected viewer inside same bush to see actor inside that bush")
	}
}



