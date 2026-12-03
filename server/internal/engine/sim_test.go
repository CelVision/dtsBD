package engine_test

import (
	"math"
	"path/filepath"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/protocol"
)

func loadTestData(t *testing.T) *config.GameData {
	t.Helper()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return gd
}

func TestSpatialGridTorusQuery(t *testing.T) {
	var g engine.SpatialGrid
	g.Insert(1, 89.0, 89.0)
	g.Insert(2, 1.0, 1.0)
	g.Insert(3, 45.0, 45.0)

	hits := g.QueryRadius(0.5, 0.5, 4.0)
	found1, found2, found3 := false, false, false
	for _, id := range hits {
		switch id {
		case 1:
			found1 = true
		case 2:
			found2 = true
		case 3:
			found3 = true
		}
	}
	if !found1 || !found2 || found3 {
		t.Fatalf("unexpected torus grid query hits near corner: %v", hits)
	}
}

func TestClubMechanicsAndAOIVision(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)

	// 1. WK 2.5m dash
	wk := w.AddPlayer("wk", "f_1.gif", 2)
	w.SetInput(wk, protocol.InputFrame{MoveX: 1, MoveY: 0, ActionBit: protocol.ActionMobilityTap})
	for i := 1; i <= 6; i++ {
		w.Step(uint64(i))
	}
	a, _ := w.GetActorCopy(wk)
	if math.Abs(a.X-47.5) > 0.15 {
		t.Fatalf("WK dash landed at X=%v, want ~47.5 (2.5m from 45.0)", a.X)
	}
	w.SetInput(wk, protocol.InputFrame{})

	// 2. WP charge 0.3s -> 4.4 m/s & early brake 0.2s stagger
	wp := w.AddPlayer("wp", "m_1.gif", 1)
	w.SetInput(wp, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionMobilityTap})
	for i := 1; i <= 12; i++ {
		w.Step(uint64(i))
	}
	ap, _ := w.GetActorCopy(wp)
	if !ap.IsCharging {
		t.Fatalf("expected WP to still be charging after 0.4s")
	}
	w.SetInput(wp, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionMobilityTap})
	w.Step(13)
	ap, _ = w.GetActorCopy(wp)
	if ap.StaggerLeft <= 0 || ap.IsCharging {
		t.Fatalf("expected WP early brake to trigger stagger (StaggerLeft=%v, IsCharging=%v)", ap.StaggerLeft, ap.IsCharging)
	}

	// 3. WC hold sprint interrupted vs UnbrokenTalent
	wc := w.AddPlayer("wc", "m_3.gif", 3)
	w.SetInput(wc, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionHoldMobility})
	for i := 1; i <= 16; i++ {
		w.Step(uint64(i))
	}
	ac, _ := w.GetActorCopy(wc)
	if ac.SprintAccel < 0.49 || !ac.IsSprinting || math.Abs(ac.CurrentSpeed-4.2) > 0.05 {
		t.Fatalf("expected WC SprintAccel ~0.5, IsSprinting=true, speed ~4.2, got accel=%v sprinting=%v speed=%v", ac.SprintAccel, ac.IsSprinting, ac.CurrentSpeed)
	}
	w.SetInput(wc, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionHoldMobility | protocol.ActionAttack})
	w.Step(17)
	ac, _ = w.GetActorCopy(wc)
	if ac.SprintAccel != 0 {
		t.Fatalf("expected attack without talent to interrupt WC sprint, SprintAccel=%v", ac.SprintAccel)
	}
	w.ToggleUnbrokenTalent(wc)
	for i := 18; i <= 70; i++ {
		w.Step(uint64(i))
	}
	w.SetInput(wc, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionHoldMobility})
	for i := 71; i <= 88; i++ {
		w.Step(uint64(i))
	}
	w.SetInput(wc, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionHoldMobility | protocol.ActionAttack})
	w.Step(89)
	ac, _ = w.GetActorCopy(wc)
	if ac.SprintAccel < 0.45 {
		t.Fatalf("expected WC sprint with talent to continue unbroken, got SprintAccel=%v", ac.SprintAccel)
	}

	// 4. WG 2.2m roll & WD 0.8 m/s stealth + 2.5m reveal
	wg := w.AddPlayer("wg", "f_4.gif", 4)
	w.SetInput(wg, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap})
	for i := 1; i <= 16; i++ {
		w.Step(uint64(i))
	}
	ag, _ := w.GetActorCopy(wg)
	if math.Abs(ag.X-47.2) > 0.25 {
		t.Fatalf("WG roll landed at X=%v, want ~47.2 (2.2m from 45.0)", ag.X)
	}

	w2 := engine.NewSimWorld(gd)
	wk2 := w2.AddPlayer("wk2", "f_1.gif", 2)
	for i := 1; i <= 50; i++ {
		w2.SetInput(wk2, protocol.InputFrame{MoveX: 1})
		w2.Step(uint64(i))
	}
	wd := w2.AddPlayer("wd", "f_8.gif", 5)
	for i := 1; i <= 15; i++ {
		w2.SetInput(wd, protocol.InputFrame{MoveX: -1, ActionBit: protocol.ActionHoldMobility})
		w2.Step(uint64(50 + i))
	}
	ad, _ := w2.GetActorCopy(wd)
	if math.Abs(ad.X-44.6) > 0.15 || !ad.IsStealthing {
		t.Fatalf("WD stealth expected X~44.6 and IsStealthing=true, got X=%v stealth=%v", ad.X, ad.IsStealthing)
	}

	snapWK2, _, ok := w2.BuildSnapshotFor(66, wk2)
	if !ok {
		t.Fatalf("BuildSnapshotFor wk2 failed")
	}
	for _, seen := range snapWK2.Actors {
		if seen.ID == wd {
			t.Fatalf("expected stealthing WD (>2.5m detect radius) to be hidden from AOI")
		}
	}

	snapWK, _, ok := w.BuildSnapshotFor(90, wk)
	if !ok {
		t.Fatalf("BuildSnapshotFor wk failed")
	}
	if len(snapWK.Items) == 0 {
		t.Fatalf("expected ground items inside wk loot sense circle")
	}
}

func TestQuickModeUniverseIntelAndRightMenuActions(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)

	// 1. 11 maps active, each stocked with at least 2 rare large chests (+ small caches)
	maps := w.ActiveMapIDs()
	if len(maps) != 11 {
		t.Fatalf("expected 11 active quick mode maps, got %d (%v)", len(maps), maps)
	}
	for _, mid := range maps {
		if got := w.ZoneChestCount(mid); got < 2 {
			t.Fatalf("map %d expected at least 2 chests, got %d", mid, got)
		}
	}

	// 2. Qualitative enemy intel anti-leak check (switch to combat 12.5m vision & walk east 90 ticks toward elite bot at 43,30)
	pid := w.AddPlayer("tester", "f_0.gif", 2)
	w.CycleStance(pid) // combat: 12.5m enemy vision
	w.ApplyDemoStatus(pid)
	for i := 1; i <= 90; i++ {
		w.SetInput(pid, protocol.InputFrame{MoveX: 1})
		w.Step(uint64(i))
	}
	snap, _, ok := w.BuildSnapshotFor(90, pid)
	if !ok {
		t.Fatalf("BuildSnapshotFor failed")
	}
	if len(snap.Actors) == 0 {
		t.Fatalf("expected at least 1 visible bot near spawn")
	}
	for _, enemy := range snap.Actors {
		if enemy.HP != 0 || enemy.MaxHP != 0 || enemy.Att != 0 || enemy.Def != 0 || enemy.Money != 0 {
			t.Fatalf("enemy leaked exact numeric stats: %+v", enemy)
		}
		if enemy.HPState == "" || enemy.SPState == "" || enemy.RageState == "" || enemy.WepeState == "" {
			t.Fatalf("enemy missing qualitative states: %+v", enemy)
		}
	}

	// 3. Equip slot 4 (制式长刀 WK) & heal injury + skill upgrade + shop buy
	w.EquipFromBag(pid, 4)
	pCopy, _ := w.GetActorCopy(pid)
	if pCopy.Equipment["weapon"].Name != "制式长刀" {
		t.Fatalf("expected equipped weapon 制式长刀, got %q", pCopy.Equipment["weapon"].Name)
	}
	beforeInj := len(pCopy.Injuries)
	if beforeInj < 2 {
		t.Fatalf("expected ApplyDemoStatus injuries >=2, got %q", pCopy.Injuries)
	}
	spBeforeHeal := pCopy.SP
	if spBeforeHeal >= 400 {
		t.Fatalf("expected walking while injured to drain SP below 400, got %d", spBeforeHeal)
	}
	w.HealInjury(pid)
	pCopy, _ = w.GetActorCopy(pid)
	if len(pCopy.Injuries) != beforeInj-1 || pCopy.SP != spBeforeHeal-50 {
		t.Fatalf("expected HealInjury to remove 1 injury (%d->%d) and spend 50 SP, got injuries=%q sp=%d (want %d)", beforeInj, beforeInj-1, pCopy.Injuries, pCopy.SP, spBeforeHeal-50)
	}

	w.UpgradeSkill(pid, "s_hp")
	pCopy, _ = w.GetActorCopy(pid)
	if pCopy.MaxHP != 403 || pCopy.SkillPoints != 4 {
		t.Fatalf("expected legacy s_hp upgrade MaxHP=403 SPts=4, got %d/%d", pCopy.MaxHP, pCopy.SkillPoints)
	}

	// 4. Buy shop item in Map 0 (now uses 0.6s channel -> 20 ticks)
	w.SetInput(pid, protocol.InputFrame{})
	w.BuyShopItem(pid, 0)
	for i := 91; i <= 112; i++ {
		w.Step(uint64(i))
	}
	pCopy, _ = w.GetActorCopy(pid)
	if pCopy.Money >= 1200 {
		t.Fatalf("expected shop purchase after 0.6s channel to deduct money, remaining=%d", pCopy.Money)
	}

	// 5. Craft recipe 0 (杂炊 + 松茸 -> 松茸御饭) on Map 0
	crafter := w.AddPlayer("crafter", "f_0.gif", 2)
	for i := 0; i < 55; i++ {
		w.SetInput(crafter, protocol.InputFrame{MoveX: -1, MoveY: -0.2})
		w.Step(uint64(200 + i))
	}
	w.Interact(crafter)
	for i := 0; i < 105; i++ {
		w.SetInput(crafter, protocol.InputFrame{MoveX: 1, MoveY: 0})
		w.Step(uint64(260 + i))
	}
	w.Interact(crafter)
	w.CraftRecipe(crafter, 0)
	crCopy, _ := w.GetActorCopy(crafter)
	foundCrafted := false
	for _, it := range crCopy.Inventory {
		if it.Name == "松茸御饭" {
			foundCrafted = true
			break
		}
	}
	if !foundCrafted {
		t.Fatalf("expected crafted 松茸御饭 in inventory, got %+v", crCopy.Inventory)
	}

	// 6. Test Teleport 3s+1s cleanly (isolated from combat interference):
	w4 := engine.NewSimWorld(gd)
	tp := w4.AddPlayer("teleporter", "f_0.gif", 2)
	var targetMap int
	for _, mid := range w4.ActiveMapIDs() {
		if mid == 0 {
			continue
		}
		snapCheck, _, _ := w4.BuildSnapshotFor(0, tp)
		restricted := false
		for _, m := range snapCheck.Maps {
			if m.ID == mid && m.Restricted {
				restricted = true
				break
			}
		}
		if !restricted {
			targetMap = mid
			break
		}
	}
	if targetMap == 0 {
		t.Fatalf("expected an initially open non-0 map in ActiveMapIDs: %v", w4.ActiveMapIDs())
	}
	w4.StartTeleport(tp, targetMap)
	w4.SetInput(tp, protocol.InputFrame{MoveX: 1})
	w4.Step(1)
	tpCopy, _ := w4.GetActorCopy(tp)
	if tpCopy.TeleportActive || tpCopy.MapID != 0 {
		t.Fatalf("expected movement during 0~1s cast to cancel teleport, active=%v map=%d", tpCopy.TeleportActive, tpCopy.MapID)
	}

	w4.SetInput(tp, protocol.InputFrame{})
	w4.StartTeleport(tp, targetMap)
	for tick := 2; tick <= 130; tick++ {
		w4.Step(uint64(tick))
	}
	tpCopy, _ = w4.GetActorCopy(tp)
	if tpCopy.MapID != targetMap || tpCopy.TeleportActive {
		t.Fatalf("expected teleport completion to map %d, got map=%d active=%v left=%v", targetMap, tpCopy.MapID, tpCopy.TeleportActive, tpCopy.TeleportLeft)
	}
}

func TestUpdatedWeaponMechanicsWF_WC_WG(t *testing.T) {
	gd := loadTestData(t)

	// 1. WF: forward long-strip magic wave hits at 4.0m ahead (> melee 2.2m), misses off-axis laterally
	wWF := engine.NewSimWorld(gd)
	wf := wWF.AddPlayer("wf_test", "f_11.gif", 9)
	targetAhead := wWF.AddPlayer("ahead", "m_1.gif", 1)
	// Walk ahead east for 40 ticks -> 4.0m east (34.0, 30)
	for i := 1; i <= 40; i++ {
		wWF.SetInput(targetAhead, protocol.InputFrame{MoveX: 1})
		wWF.Step(uint64(i))
	}
	wWF.SetInput(targetAhead, protocol.InputFrame{})
	wWF.SetInput(wf, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wWF.Step(41)
	snapWF, _, _ := wWF.BuildSnapshotFor(41, wf)
	foundWave := false
	for _, s := range snapWF.Slashes {
		if s.Kind == "WF_wave" && s.RadiusM >= 4.4 && s.WidthM > 1.0 {
			foundWave = true
		}
	}
	if !foundWave {
		t.Fatalf("expected WF_wave slash FX in snapshot, got %+v", snapWF.Slashes)
	}
	ahCopy, _ := wWF.GetActorCopy(targetAhead)
	if ahCopy.HP >= ahCopy.MaxHP {
		t.Fatalf("expected WF wave to hit target at 4.0m ahead, HP=%d/%d", ahCopy.HP, ahCopy.MaxHP)
	}

	// 2. WC: hold-to-aim does not release until ActionHoldAttack released, then spawns slower 8.5 m/s lob
	wWC := engine.NewSimWorld(gd)
	wc := wWC.AddPlayer("wc_test", "m_3.gif", 3)
	wWC.SetInput(wc, protocol.InputFrame{AimYaw: 0, AimDistM: 6.5, ActionBit: protocol.ActionHoldAttack})
	for i := 1; i <= 5; i++ {
		wWC.Step(uint64(i))
	}
	snapHold, _, _ := wWC.BuildSnapshotFor(5, wc)
	if !snapHold.Self.AimingThrow || len(snapHold.Projectiles) != 0 {
		t.Fatalf("expected aimingThrow=true and 0 projectiles while holding, got aiming=%v proj=%d", snapHold.Self.AimingThrow, len(snapHold.Projectiles))
	}
	wWC.SetInput(wc, protocol.InputFrame{AimYaw: 0, AimDistM: 6.5, ActionBit: 0})
	wWC.Step(6)
	snapRel, _, _ := wWC.BuildSnapshotFor(6, wc)
	if snapRel.Self.AimingThrow || len(snapRel.Projectiles) != 1 {
		t.Fatalf("expected throw release to spawn 1 projectile, got aiming=%v proj=%d", snapRel.Self.AimingThrow, len(snapRel.Projectiles))
	}
	pSpd := math.Hypot(snapRel.Projectiles[0].VX, snapRel.Projectiles[0].VY)
	if math.Abs(pSpd-8.5) > 0.2 {
		t.Fatalf("expected slower WC projectile speed ~8.5 m/s, got %v", pSpd)
	}

	// 3. WG: original weapon.Stack ammo tracking & 12-round GB reload cap, auto/manual reload
	wWG := engine.NewSimWorld(gd)
	wg := wWG.AddPlayer("wg_test", "f_4.gif", 4)
	wWG.SetInput(wg, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wWG.Step(1)
	gCopy, _ := wWG.GetActorCopy(wg)
	if gCopy.MagAmmo != 11 || gCopy.MagMax != 12 {
		t.Fatalf("expected WG 11/12 after 1 shot, got %d/%d", gCopy.MagAmmo, gCopy.MagMax)
	}
	wWG.ManualReload(wg)
	gCopy, _ = wWG.GetActorCopy(wg)
	if gCopy.ReloadLeft < 1.5 {
		t.Fatalf("expected ManualReload ~1.8s, got %v", gCopy.ReloadLeft)
	}
}

func TestM22CorpseLootAndChannelInterrupts(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)

	p := w.AddPlayer("looter", "f_0.gif", 2)
	// Inflict damage via demo status then consume bag slot 2 (面包, HH, 0.5s movable channel)
	w.ApplyDemoStatus(p)
	w.Step(1)

	// Consumables should complete in 0.5s (16 ticks) even while moving
	w.UseBagSlot(p, 2)
	pCopy, _ := w.GetActorCopy(p)
	if !pCopy.Channel.Active || math.Abs(pCopy.Channel.TotalSec-0.5) > 1e-6 || pCopy.Channel.MoveCancels {
		t.Fatalf("expected 面包 channel TotalSec=0.5 MoveCancels=false, got %+v", pCopy.Channel)
	}
	w.SetInput(p, protocol.InputFrame{MoveX: 1})
	for i := 2; i <= 17; i++ {
		w.Step(uint64(i))
	}
	pCopy, _ = w.GetActorCopy(p)
	if pCopy.Channel.Active {
		t.Fatalf("expected 0.5s movable consumable channel to finish while moving, left=%v", pCopy.Channel.LeftSec)
	}
	if pCopy.Inventory[0].Stack != 2 {
		t.Fatalf("expected 面包 stack 3->2 after 0.5s movable channel, got stack=%d", pCopy.Inventory[0].Stack)
	}

	// Combat action should still cancel an active consumable channel without consuming the item
	w.SetInput(p, protocol.InputFrame{})
	w.UseBagSlot(p, 3)
	w.SetInput(p, protocol.InputFrame{ActionBit: protocol.ActionAttack})
	w.Step(18)
	pCopy, _ = w.GetActorCopy(p)
	if pCopy.Channel.Active {
		t.Fatalf("expected attack action to cancel consumable channel")
	}

	// Verify DropBagSlot empties slot [3] while preserving fixed slot numbers for remaining items
	beforeSnap, _, _ := w.BuildSnapshotFor(19, p)
	w.DropBagSlot(p, 3)
	afterSnap, _, _ := w.BuildSnapshotFor(20, p)
	if len(afterSnap.Inventory) != len(beforeSnap.Inventory)-1 {
		t.Fatalf("expected DropBagSlot to remove 1 active bag entry %d -> %d, got %d", len(beforeSnap.Inventory), len(beforeSnap.Inventory)-1, len(afterSnap.Inventory))
	}
	for _, it := range afterSnap.Inventory {
		if it.Slot == 3 {
			t.Fatalf("expected slot 3 to remain empty after DropBagSlot(p, 3), got %+v", afterSnap.Inventory)
		}
	}

	// Test killing an actor creates a lootable Corpse with money & items
	wKill := engine.NewSimWorld(gd)
	killer := wKill.AddPlayer("killer", "f_0.gif", 2)
	_ = wKill.AddPlayer("victim", "m_1.gif", 1)
	for round := 0; round < 15; round++ {
		wKill.SetInput(killer, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
		for t := 0; t < 12; t++ {
			wKill.Step(uint64(round*12 + t + 1))
		}
	}
	snap, _, _ := wKill.BuildSnapshotFor(200, killer)
	if len(snap.Corpses) == 0 {
		t.Fatalf("expected defeated victim to spawn a lootable Corpse box")
	}
	cid := snap.Corpses[0].ID

	// Movement must still interrupt corpse looting
	wKill.StartLootCorpse(killer, cid, -1)
	wKill.SetInput(killer, protocol.InputFrame{MoveX: 1})
	wKill.Step(201)
	kCopy, _ := wKill.GetActorCopy(killer)
	if kCopy.Channel.Active {
		t.Fatalf("expected movement to cancel corpse loot channel")
	}

	// Stand still to finish 0.8s corpse loot
	wKill.SetInput(killer, protocol.InputFrame{})
	moneyBefore := snap.Self.Money
	wKill.StartLootCorpse(killer, cid, -1)
	for t := 2; t <= 27; t++ {
		wKill.Step(uint64(200 + t))
	}
	kCopy, _ = wKill.GetActorCopy(killer)
	if kCopy.Money <= moneyBefore {
		t.Fatalf("expected looting corpse money to increase Money > %d, got %d", moneyBefore, kCopy.Money)
	}
}

func TestWDMineCapAndUpgrade(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)
	p := w.AddPlayer("bomber", "m_3.gif", 5)

	snap0, _, _ := w.BuildSnapshotFor(0, p)
	if snap0.Self.MaxMines != 1 {
		t.Fatalf("expected initial WD MaxMines=1, got %d", snap0.Self.MaxMines)
	}

	// Deploy 1st mine
	w.SetInput(p, protocol.InputFrame{ActionBit: protocol.ActionAttack})
	w.Step(1)
	snap1, _, _ := w.BuildSnapshotFor(1, p)
	if snap1.Self.PendingMines+snap1.Self.ArmedMines != 1 {
		t.Fatalf("expected 1 deployed mine, got pending=%d armed=%d", snap1.Self.PendingMines, snap1.Self.ArmedMines)
	}

	// Wait past AttackCD and attempt 2nd mine while cap=1 -> must be blocked
	w.SetInput(p, protocol.InputFrame{})
	for i := 2; i <= 20; i++ {
		w.Step(uint64(i))
	}
	w.SetInput(p, protocol.InputFrame{ActionBit: protocol.ActionAttack})
	w.Step(21)
	snap2, _, _ := w.BuildSnapshotFor(21, p)
	if snap2.Self.PendingMines+snap2.Self.ArmedMines != 1 {
		t.Fatalf("expected mine count capped at 1 before upgrade, got %d+%d", snap2.Self.PendingMines, snap2.Self.ArmedMines)
	}

	// Upgrade wd_multi_mine -> cap becomes 2
	w.UpgradeSkill(p, "wd_multi_mine")
	pCopy, _ := w.GetActorCopy(p)
	if pCopy.SkillLevels["wd_multi_mine"] != 1 {
		t.Fatalf("expected wd_multi_mine level 1, got %d", pCopy.SkillLevels["wd_multi_mine"])
	}
	snapUp, _, _ := w.BuildSnapshotFor(22, p)
	if snapUp.Self.MaxMines != 2 {
		t.Fatalf("expected upgraded WD MaxMines=2, got %d", snapUp.Self.MaxMines)
	}

	// Clear AttackCD and deploy 2nd mine
	w.SetInput(p, protocol.InputFrame{})
	for i := 23; i <= 32; i++ {
		w.Step(uint64(i))
	}
	w.SetInput(p, protocol.InputFrame{ActionBit: protocol.ActionAttack})
	w.Step(33)
	snap3, _, _ := w.BuildSnapshotFor(33, p)
	if snap3.Self.PendingMines+snap3.Self.ArmedMines != 2 {
		t.Fatalf("expected 2 deployed mines after upgrade, got %d+%d", snap3.Self.PendingMines, snap3.Self.ArmedMines)
	}

	// Attempt 3rd mine while cap=2 -> blocked
	w.SetInput(p, protocol.InputFrame{})
	for i := 34; i <= 54; i++ {
		w.Step(uint64(i))
	}
	w.SetInput(p, protocol.InputFrame{ActionBit: protocol.ActionAttack})
	w.Step(55)
	snap4, _, _ := w.BuildSnapshotFor(55, p)
	if snap4.Self.PendingMines+snap4.Self.ArmedMines != 2 {
		t.Fatalf("expected mine count capped at 2, got %d+%d", snap4.Self.PendingMines, snap4.Self.ArmedMines)
	}

	// Arm mines (> 2.0s = 65 ticks), detonate, and verify deployment works again
	w.SetInput(p, protocol.InputFrame{})
	for i := 56; i <= 125; i++ {
		w.Step(uint64(i))
	}
	w.DetonateMines(p)
	snap5, _, _ := w.BuildSnapshotFor(126, p)
	if snap5.Self.PendingMines+snap5.Self.ArmedMines != 0 {
		t.Fatalf("expected 0 mines after detonate, got %d+%d", snap5.Self.PendingMines, snap5.Self.ArmedMines)
	}
	w.SetInput(p, protocol.InputFrame{ActionBit: protocol.ActionAttack})
	w.Step(127)
	snap6, _, _ := w.BuildSnapshotFor(127, p)
	if snap6.Self.PendingMines+snap6.Self.ArmedMines != 1 {
		t.Fatalf("expected able to deploy 1 mine after detonate, got %d+%d", snap6.Self.PendingMines, snap6.Self.ArmedMines)
	}
}

func TestClubWeaponAffinityMismatchAndBaseWeapon(t *testing.T) {
	gd := loadTestData(t)

	// 1. Club 4 (WG) equips 制式长刀 (WK) from bag slot 4 -> club preserved, specials/passives disabled, base WK works
	w := engine.NewSimWorld(gd)
	wg := w.AddPlayer("sniper", "f_4.gif", 4)
	snapInit, _, _ := w.BuildSnapshotFor(0, wg)
	if !snapInit.Self.WeaponMatched || snapInit.Self.WeaponKey != "WG" || snapInit.Self.SectorBonusM <= 0 {
		t.Fatalf("expected initial Club 4 WG matched with sniper sector, got matched=%v wep=%s sector=%v", snapInit.Self.WeaponMatched, snapInit.Self.WeaponKey, snapInit.Self.SectorBonusM)
	}

	w.EquipFromBag(wg, 4) // equip 制式长刀 (WK)
	cCopy, _ := w.GetActorCopy(wg)
	if cCopy.ClubID != 4 {
		t.Fatalf("expected equipping mismatched WK NOT to change ClubID=4, got %d", cCopy.ClubID)
	}
	snapMismatch, _, _ := w.BuildSnapshotFor(1, wg)
	if snapMismatch.Self.WeaponMatched || snapMismatch.Self.WeaponKey != "WK" || snapMismatch.Self.ClubWeaponKey != "WG" || snapMismatch.Self.SectorBonusM != 0 {
		t.Fatalf("expected mismatched snapshot WeaponKey=WK ClubWeaponKey=WG WeaponMatched=false SectorBonusM=0, got %+v", snapMismatch.Self)
	}

	// Mobility tap (WG roll) & Active (WG suppress) must be disabled
	startX := snapMismatch.Self.X
	w.SetInput(wg, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap | protocol.ActionActive})
	for i := 2; i <= 6; i++ {
		w.Step(uint64(i))
	}
	cCopy, _ = w.GetActorCopy(wg)
	snapAfterMob, _, _ := w.BuildSnapshotFor(6, wg)
	if cCopy.MobilityCD != 0 || cCopy.ActiveCD != 0 || cCopy.RollLeft > 0 || len(snapAfterMob.Projectiles) != 0 {
		t.Fatalf("expected club mobility & active disabled on mismatch, mobCD=%v actCD=%v roll=%v proj=%d xStart=%v xNow=%v",
			cCopy.MobilityCD, cCopy.ActiveCD, cCopy.RollLeft, len(snapAfterMob.Projectiles), startX, snapAfterMob.Self.X)
	}

	// Base weapon attack (WK) must still swing and NOT trigger WK 3-hit combo passive
	w.SetInput(wg, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(7)
	cCopy, _ = w.GetActorCopy(wg)
	snapAtk, _, _ := w.BuildSnapshotFor(7, wg)
	foundWKSlash := false
	for _, s := range snapAtk.Slashes {
		if s.OwnerID == wg && s.Kind == "WK" {
			foundWKSlash = true
			break
		}
	}
	if !foundWKSlash || cCopy.ComboStep != 0 {
		t.Fatalf("expected base WK slash to fire with ComboStep=0 on Club 4 mismatch, slash=%v combo=%d", foundWKSlash, cCopy.ComboStep)
	}

	// Re-equip original WG weapon from slot 4 -> affinity & club skills restored
	w.SetInput(wg, protocol.InputFrame{})
	w.Step(8)
	w.EquipFromBag(wg, 4)
	snapRestored, _, _ := w.BuildSnapshotFor(9, wg)
	if !snapRestored.Self.WeaponMatched || snapRestored.Self.WeaponKey != "WG" || snapRestored.Self.SectorBonusM <= 0 {
		t.Fatalf("expected restored WG weapon affinity, got %+v", snapRestored.Self)
	}
	w.SetInput(wg, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap})
	w.Step(10)
	cCopy, _ = w.GetActorCopy(wg)
	if cCopy.RollLeft <= 0 || cCopy.MobilityCD <= 0 {
		t.Fatalf("expected WG roll restored after re-equipping WG, roll=%v cd=%v", cCopy.RollLeft, cCopy.MobilityCD)
	}

	// 2. Club 5 (WD) upgraded wd_multi_mine (costs [2,5,10]) -> equips WK -> MaxMines reverts to 1, stealth & smoke disabled
	w2 := engine.NewSimWorld(gd)
	wd := w2.AddPlayer("bomber", "f_8.gif", 5)
	// Grant enough points for lv1 (cost 2) + lv2 (cost 5)
	w2.UpgradeSkill(wd, "wd_multi_mine") // -2 => left 3, lv1 -> MaxMines=2
	sWD1, _, _ := w2.BuildSnapshotFor(1, wd)
	if sWD1.Self.MaxMines != 2 {
		t.Fatalf("expected lv1 wd_multi_mine MaxMines=2, got %d", sWD1.Self.MaxMines)
	}
	w2.UpgradeSkill(wd, "wd_multi_mine") // needs 5, fails cleanly with 3 remaining
	sWDCapCheck, _, _ := w2.BuildSnapshotFor(1, wd)
	if sWDCapCheck.Self.MaxMines != 2 {
		t.Fatalf("expected insufficient SP (3<5) to keep MaxMines=2, got %d", sWDCapCheck.Self.MaxMines)
	}
	w2.EquipFromBag(wd, 4) // WK mismatch
	w2.SetInput(wd, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionHoldMobility | protocol.ActionActive})
	w2.Step(2)
	wdCopy, _ := w2.GetActorCopy(wd)
	sWDMis, _, _ := w2.BuildSnapshotFor(2, wd)
	if sWDMis.Self.WeaponMatched || sWDMis.Self.MaxMines != 1 || wdCopy.IsStealthing || len(sWDMis.Smokes) != 0 || wdCopy.ActiveCD != 0 {
		t.Fatalf("expected Club 5 passives/stealth/smoke disabled on WK mismatch, matched=%v maxMines=%d stealth=%v smokes=%d actCD=%v",
			sWDMis.Self.WeaponMatched, sWDMis.Self.MaxMines, wdCopy.IsStealthing, len(sWDMis.Smokes), wdCopy.ActiveCD)
	}

	// 3. Club 1 (WP) equips WK -> charge/super armor disabled, base WK swing works
	w3 := engine.NewSimWorld(gd)
	wp := w3.AddPlayer("brawler", "m_1.gif", 1)
	w3.EquipFromBag(wp, 4)
	w3.SetInput(wp, protocol.InputFrame{ActionBit: protocol.ActionMobilityTap | protocol.ActionAttack})
	w3.Step(1)
	wpCopy, _ := w3.GetActorCopy(wp)
	sWP, _, _ := w3.BuildSnapshotFor(1, wp)
	if wpCopy.IsCharging || sWP.Self.SuperArmor || len(sWP.Slashes) == 0 {
		t.Fatalf("expected Club 1 charge/superArmor disabled on WK mismatch while WK swings, charging=%v sa=%v slashes=%d",
			wpCopy.IsCharging, sWP.Self.SuperArmor, len(sWP.Slashes))
	}
}

func TestM2NpcStageSpawningAndEvolution(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)
	p := w.AddPlayer("hero_tester", "f_0.gif", 4) // WG sniper
	for k := 0; k < 5; k++ {
		w.UpgradeSkill(p, "s_ad")
	}

	// 1. Stage 0 (0禁): strictly minions (TypeID 90/91/92), zero holograms/artisans/bosses
	bots0 := w.AllBotsSummary()
	if len(bots0) == 0 {
		t.Fatalf("expected 0禁 to spawn initial minion bots")
	}
	for _, b := range bots0 {
		if b.Tier != "minion" || (b.NpcType != 90 && b.NpcType != 91 && b.NpcType != 92) {
			t.Fatalf("0禁 leaked non-minion NPC: %s (type=%d tier=%s)", b.Name, b.NpcType, b.Tier)
		}
		bCopy, _ := w.GetActorCopy(b.ID)
		if math.Abs(bCopy.SpeedMult-1.0/3.0) > 1e-6 {
			t.Fatalf("expected 0禁 minion %s SpeedMult=1/3, got %v", b.Name, bCopy.SpeedMult)
		}
	}

	// Kill a Map 0 minion (now wearing real npcs.json armor) and ensure killed NPCs do NOT auto-respawn on a timer
	var map0TargetID uint64
	for _, b := range bots0 {
		bCopy, _ := w.GetActorCopy(b.ID)
		if bCopy.MapID == 0 {
			map0TargetID = b.ID
			break
		}
	}
	tickSeq := uint64(0)
	for step := 1; step <= 480; step++ {
		tickSeq++
		tCopy, alive := w.GetActorCopy(map0TargetID)
		if !alive || !tCopy.Alive {
			break
		}
		pCur, _ := w.GetActorCopy(p)
		dx := engine.WrapDelta(tCopy.X-pCur.X, engine.MapSize)
		dy := engine.WrapDelta(tCopy.Y-pCur.Y, engine.MapSize)
		dist := math.Hypot(dx, dy)
		if dist < 1e-4 {
			dist = 1e-4
		}
		in := protocol.InputFrame{AimYaw: math.Atan2(dy, dx)}
		if dist > 4.0 {
			in.MoveX = dx / dist
			in.MoveY = dy / dist
		}
		if dist <= 12.0 {
			in.ActionBit = protocol.ActionAttack
		}
		w.SetInput(p, in)
		w.Step(tickSeq)
	}
	w.SetInput(p, protocol.InputFrame{})
	afterKillCount := len(w.AllBotsSummary())
	if afterKillCount >= len(bots0) {
		t.Fatalf("expected killing a Map 0 minion to reduce live count (%d -> < %d)", len(bots0), afterKillCount)
	}
	for tick := 0; tick <= 280; tick++ {
		tickSeq++
		w.Step(tickSeq)
	}
	if len(w.AllBotsSummary()) != afterKillCount {
		t.Fatalf("killed minion unexpectedly respawned on timer (%d -> %d)", afterKillCount, len(w.AllBotsSummary()))
	}

	// 2. Stage 1 (1禁): spawns 全息幻象 (Type 2), 真职人 (Type 11), 循环使者 (Type 13)
	w.AdvanceRestrictionStage(p)
	snap1, _, _ := w.BuildSnapshotFor(681, p)
	if snap1.RestrictStage != 1 {
		t.Fatalf("expected RestrictStage=1, got %d", snap1.RestrictStage)
	}
	seenType2, seenType11, seenType13 := 0, 0, 0
	for _, b := range w.AllBotsSummary() {
		bCopy, _ := w.GetActorCopy(b.ID)
		switch b.NpcType {
		case 2:
			seenType2++
			if b.RadiusM < 0.6 {
				t.Fatalf("expected 全息幻象 enlarged radius >= 0.6, got %v", b.RadiusM)
			}
			if math.Abs(bCopy.SpeedMult-0.5) > 1e-6 {
				t.Fatalf("expected 全息幻象 %s SpeedMult=1/2, got %v", b.Name, bCopy.SpeedMult)
			}
		case 11:
			seenType11++
			if math.Abs(bCopy.SpeedMult-0.5) > 1e-6 {
				t.Fatalf("expected 真职人 %s SpeedMult=1/2, got %v", b.Name, bCopy.SpeedMult)
			}
		case 13:
			seenType13++
		}
	}
	if seenType2 != 8 || seenType11 != 6 || seenType13 != 3 {
		t.Fatalf("expected 1禁 spawns Type2=8 Type11=6 Type13=3, got %d/%d/%d", seenType2, seenType11, seenType13)
	}

	// 3. Stage 2 (2禁): spawns 杏仁豆腐 (Type 5), 黑幕 (Type 6), 数据碎片三女主 (Type 14)
	w.AdvanceRestrictionStage(p)
	snap2, _, _ := w.BuildSnapshotFor(682, p)
	if snap2.RestrictStage != 2 {
		t.Fatalf("expected RestrictStage=2, got %d", snap2.RestrictStage)
	}
	seenType5, seenType6, seenType14 := 0, 0, 0
	var heroineID uint64
	var heroineMap int
	var heroineX, heroineY float64
	for _, b := range w.AllBotsSummary() {
		bCopy, _ := w.GetActorCopy(b.ID)
		switch b.NpcType {
		case 5:
			seenType5++
			if math.Abs(bCopy.SpeedMult-2.0/3.0) > 1e-6 {
				t.Fatalf("expected 杏仁豆腐 %s SpeedMult=2/3, got %v", b.Name, bCopy.SpeedMult)
			}
		case 6:
			seenType6++
			if math.Abs(bCopy.SpeedMult-2.0/3.0) > 1e-6 {
				t.Fatalf("expected 黑幕 %s SpeedMult=2/3, got %v", b.Name, bCopy.SpeedMult)
			}
		case 14:
			seenType14++
			if heroineID == 0 {
				heroineID = b.ID
				heroineMap = bCopy.MapID
				heroineX = b.X
				heroineY = b.Y
			}
		}
	}
	if seenType5 != 4 || seenType6 != 2 || seenType14 != 3 {
		t.Fatalf("expected 2禁 spawns Type5=4 Type6=2 Type14=3, got %d/%d/%d", seenType5, seenType6, seenType14)
	}

	// 4. Defeat Phase-1 数据碎片 heroine using WF spirit waves (pierces high authentic boss armor via true/elemental damage) -> verify evolution
	w.SwitchClub(p, 9) // WF spirit waves (trueDmg + frost elemental vs real ~2000 DEF boss armor)
	for h := 0; h < 4; h++ {
		w.HealInjury(p)
	}
	w.UseBagSlot(p, 3) // drink 矿泉水 to restore SP after Stage-0 fight
	for i := 0; i < 20; i++ {
		tickSeq++
		w.Step(tickSeq)
	}
	w.CycleStance(p) // ensure combat stance (full speed & attack)
	tickNum := tickSeq + 1
	for attempt := 0; attempt < 15; attempt++ {
		curSnap, _, _ := w.BuildSnapshotFor(tickNum, p)
		if curSnap.MapID == heroineMap {
			break
		}
		if attempt > 0 {
			// Dash away & clear nearby pursuers before the 1s interruptible cast
			w.SetInput(p, protocol.InputFrame{MoveX: 1, MoveY: 0.4, AimYaw: 0.38, ActionBit: protocol.ActionMobilityTap | protocol.ActionAttack})
			for m := 0; m < 65; m++ {
				tickNum++
				w.Step(tickNum)
			}
			w.SetInput(p, protocol.InputFrame{})
		}
		curSnap, _, _ = w.BuildSnapshotFor(tickNum, p)
		if curSnap.MapID == heroineMap {
			break
		}
		if curSnap.Self.TeleportPhase == "" {
			w.StartTeleport(p, heroineMap)
		}
		for s := 0; s < 140; s++ {
			tickNum++
			w.Step(tickNum)
		}
	}
	evolvedObserved := false
	lastSelfX, lastSelfY := 0.0, 0.0
	stuckTicks := 0
	lastHeroineHP := -1
	noDamageTicks := 0
	strafeTicks := 0
	strafeSign := 1.0
	for step := 0; step < 2400; step++ {
		tickNum++
		curSnap, _, _ := w.BuildSnapshotFor(tickNum, p)
		var hCur *protocol.ActorView
		for _, b := range w.AllBotsSummary() {
			if b.ID == heroineID {
				copyB := b
				hCur = &copyB
				break
			}
		}
		if hCur == nil {
			t.Fatalf("heroine disappeared without evolving")
		}
		heroineX, heroineY = hCur.X, hCur.Y
		if hCur.Name == "守卫者 静流" || hCur.Name == "战斗模式 梦美" || hCur.Name == "本气（？） 叶留佳" {
			evolvedObserved = true
			break
		}
		if lastHeroineHP >= 0 && hCur.HP < lastHeroineHP {
			noDamageTicks = 0
		} else {
			noDamageTicks++
		}
		lastHeroineHP = hCur.HP

		heroineVisible := false
		for _, vis := range curSnap.Actors {
			if vis.ID == heroineID {
				heroineVisible = true
				break
			}
		}
		dx := engine.WrapDelta(heroineX-curSnap.Self.X, engine.MapSize)
		dy := engine.WrapDelta(heroineY-curSnap.Self.Y, engine.MapSize)
		dist := math.Hypot(dx, dy)
		in := protocol.InputFrame{AimYaw: math.Atan2(dy, dx)}
		if math.Hypot(engine.WrapDelta(curSnap.Self.X-lastSelfX, engine.MapSize), engine.WrapDelta(curSnap.Self.Y-lastSelfY, engine.MapSize)) < 0.02 {
			stuckTicks++
		} else {
			stuckTicks = 0
		}
		lastSelfX, lastSelfY = curSnap.Self.X, curSnap.Self.Y

		if strafeTicks == 0 && (stuckTicks > 10 || (dist <= 4.5 && noDamageTicks > 45) || (!heroineVisible && dist <= 5.5)) {
			strafeTicks = 35
			strafeSign = -strafeSign
			stuckTicks = 0
			noDamageTicks = 0
		}
		if strafeTicks > 0 && dist > 1e-4 {
			strafeTicks--
			in.MoveX = strafeSign*(-dy/dist) + 0.25*(dx/dist)
			in.MoveY = strafeSign*(dx/dist) + 0.25*(dy/dist)
		} else if dist > 1.8 || !heroineVisible {
			in.MoveX = dx / dist
			in.MoveY = dy / dist
		}
		if dist > 5.5 && curSnap.Self.MobilityCD == 0 {
			in.ActionBit |= protocol.ActionMobilityTap
		}
		if dist <= 4.4 && heroineVisible {
			in.ActionBit |= protocol.ActionAttack | protocol.ActionActive
		}
		w.SetInput(p, in)
		w.Step(tickNum)
	}
	if !evolvedObserved {
		hFinal, _ := w.GetActorCopy(heroineID)
		pFinal, _ := w.GetActorCopy(p)
		t.Fatalf("expected defeating Phase-1 数据碎片 heroine (id=%d) to trigger Phase-2 evolution (hName=%q hHP=%d/%d hMap=%d pHP=%d pMap=%d)",
			heroineID, hFinal.Name, hFinal.HP, hFinal.MaxHP, hFinal.MapID, pFinal.HP, pFinal.MapID)
	}
}

func TestEngineMatchStateAndForcedEnd(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)
	p := w.AddPlayer("frame_tester", "f_0.gif", 2)

	// 1. Verify PlayerRuntime, NPCRuntime, and 0禁 initial 2 restricted maps + 3 warned maps
	pCopy, _ := w.GetActorCopy(p)
	if pCopy.Player == nil || pCopy.Player.CustomVars == nil {
		t.Fatalf("expected non-nil PlayerRuntime on human actor")
	}
	ms := w.MatchSnapshot()
	if ms.Phase != engine.MatchPhaseActive || ms.RestrictStage != 0 || ms.RestrictedCount != 2 || len(ms.AreaOrder) != 11 {
		t.Fatalf("expected initial 0禁 RestrictedCount=2 of 11 active, got phase=%s stage=%d rc=%d len=%d",
			ms.Phase, ms.RestrictStage, ms.RestrictedCount, len(ms.AreaOrder))
	}
	if len(ms.NextRestrictMapIDs()) != 3 {
		t.Fatalf("expected 3 warned NextRestrictMapIDs at 0禁, got %v", ms.NextRestrictMapIDs())
	}

	snap0, _, _ := w.BuildSnapshotFor(0, p)
	if snap0.WeatherName == "" || snap0.MaxRestrictStages != 3 || len(snap0.NextRestrictMapIDs) != 3 {
		t.Fatalf("expected WeatherName and 3 NextRestrictMapIDs in snapshot, got weather=%q max=%d next=%v",
			snap0.WeatherName, snap0.MaxRestrictStages, snap0.NextRestrictMapIDs)
	}
	restrictedCountInMaps, warnedCount := 0, 0
	restrictedSet := make(map[int]bool)
	for _, m := range snap0.Maps {
		if m.Restricted {
			restrictedCountInMaps++
			restrictedSet[m.ID] = true
		}
		if m.NextRestricted {
			warnedCount++
		}
	}
	if restrictedCountInMaps != 2 || warnedCount != 3 || !restrictedSet[0] || !restrictedSet[33] {
		t.Fatalf("expected initial 2 restricted maps to be Map 0 & Map 33 and 3 warned maps, got rc=%d warn=%d set=%v", restrictedCountInMaps, warnedCount, restrictedSet)
	}

	// Verify neutral minion at (43,30) does NOT shoot player standing 8m away ((35,30)) when unprovoked
	for i := 1; i <= 50; i++ { // move east 5.0m -> X=35.0
		w.SetInput(p, protocol.InputFrame{MoveX: 1})
		w.Step(uint64(i))
	}
	w.SetInput(p, protocol.InputFrame{})
	for i := 51; i <= 90; i++ {
		w.Step(uint64(i))
	}
	pAfterWait, _ := w.GetActorCopy(p)
	if pAfterWait.HP < pAfterWait.MaxHP {
		t.Fatalf("expected neutral 0禁 minion 8m away NOT to aggro unprovoked, player took damage HP=%d/%d", pAfterWait.HP, pAfterWait.MaxHP)
	}

	// 2. Stage 1 (1禁): 2 -> 5 restricted (6 open)
	w.AdvanceRestrictionStage(p)
	ms1 := w.MatchSnapshot()
	if ms1.RestrictStage != 1 || ms1.RestrictedCount != 5 || ms1.Phase != engine.MatchPhaseActive {
		t.Fatalf("expected 1禁 RestrictedCount=5 Phase=active, got stage=%d rc=%d phase=%s", ms1.RestrictStage, ms1.RestrictedCount, ms1.Phase)
	}

	// 3. Stage 2 (2禁): 5 -> 8 restricted (3 open), enters combo phase
	w.AdvanceRestrictionStage(p)
	ms2 := w.MatchSnapshot()
	if ms2.RestrictStage != 2 || ms2.RestrictedCount != 8 || ms2.Phase != engine.MatchPhaseCombo {
		t.Fatalf("expected 2禁 RestrictedCount=8 Phase=combo, got stage=%d rc=%d phase=%s", ms2.RestrictStage, ms2.RestrictedCount, ms2.Phase)
	}

	// 4. Stage 3 (3禁): 8 -> 11 restricted (0 open) -> Forced Ending!
	w.AdvanceRestrictionStage(p)
	snapEnd, _, _ := w.BuildSnapshotFor(95, p)
	if snapEnd.MatchPhase != string(engine.MatchPhaseEnded) || snapEnd.EndingType != "end1_all_restricted" {
		t.Fatalf("expected 3禁 to force match end1_all_restricted, got phase=%q end=%q", snapEnd.MatchPhase, snapEnd.EndingType)
	}
	ms3 := w.MatchSnapshot()
	if ms3.RestrictedCount != 11 {
		t.Fatalf("expected all 11 maps restricted at Stage 3 forced end, got %d", ms3.RestrictedCount)
	}

	// Step & further advance should be frozen while ended
	w.AdvanceRestrictionStage(p)
	if w.MatchSnapshot().RestrictStage != 3 {
		t.Fatalf("expected RestrictStage frozen at 3 when ended")
	}

	// RespawnBots resets cleanly back to 0禁 with 2 initial restricted maps
	w.RespawnBots(p)
	msReset := w.MatchSnapshot()
	if msReset.Phase != engine.MatchPhaseActive || msReset.RestrictStage != 0 || msReset.RestrictedCount != 2 {
		t.Fatalf("expected RespawnBots to reset MatchState cleanly, got %+v", msReset)
	}

	// Verify two-tier chest stocking and direct container loot in Quick Mode (90m x 90m)
	wQ := engine.NewSimWorldWithMode(gd, 20261129, "quick")
	pQ := wQ.AddPlayerWithEntrySpec(88, "looter", "f_0.gif", 2, nil, 0)
	pqCopy, _ := wQ.GetActorCopy(pQ)
	if pqCopy.MapID == 0 || pqCopy.MapID == 33 {
		t.Fatalf("expected quick mode open spawn NOT to place player in initial restricted 0 or 33, got %d", pqCopy.MapID)
	}
	snapBeforeQ, _, _ := wQ.BuildSnapshotFor(0, pQ)
	var nearestChest protocol.ChestView
	bestD := 1e9
	for _, ch := range snapBeforeQ.Chests {
		dx := engine.WrapDelta(ch.X-pqCopy.X, engine.MapSize)
		dy := engine.WrapDelta(ch.Y-pqCopy.Y, engine.MapSize)
		if d := dx*dx + dy*dy; d < bestD {
			bestD = d
			nearestChest = ch
		}
	}
	if nearestChest.ID == 0 {
		t.Fatalf("expected at least one chest in quick mode zone %d", pqCopy.MapID)
	}
	for tick := 1; tick <= 420; tick++ {
		cur, _ := wQ.GetActorCopy(pQ)
		dx := engine.WrapDelta(nearestChest.X-cur.X, engine.MapSize)
		dy := engine.WrapDelta(nearestChest.Y-cur.Y, engine.MapSize)
		dist := math.Hypot(dx, dy)
		if dist <= 1.2 {
			wQ.SetInput(pQ, protocol.InputFrame{})
			break
		}
		wQ.SetInput(pQ, protocol.InputFrame{MoveX: dx / dist, MoveY: dy / dist})
		wQ.Step(uint64(tick))
	}
	groundBefore := len(snapBeforeQ.Items)
	wQ.Interact(pQ)
	snapOpened, _, _ := wQ.BuildSnapshotFor(425, pQ)
	var openedCh *protocol.ChestView
	for i := range snapOpened.Chests {
		if snapOpened.Chests[i].ID == nearestChest.ID {
			openedCh = &snapOpened.Chests[i]
			break
		}
	}
	if openedCh == nil || !openedCh.Opened || len(openedCh.Items) == 0 {
		t.Fatalf("expected chest %d to open with visible container items, got %+v", nearestChest.ID, openedCh)
	}
	if len(snapOpened.Items) > groundBefore+2 {
		t.Fatalf("expected chest opening NOT to dump items onto ground")
	}
	wQ.LootChestItem(pQ, openedCh.ID, 0, 6)
	snapLooted, _, _ := wQ.BuildSnapshotFor(426, pQ)
	hasSlot6 := false
	for _, bi := range snapLooted.Inventory {
		if bi.Slot == 6 {
			hasSlot6 = true
		}
	}
	if !hasSlot6 {
		t.Fatalf("expected LootChestItem to place chest item into slot [6], inv=%+v", snapLooted.Inventory)
	}
}

func TestChatAndTeamSystem(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorld(gd)

	alice := w.AddPlayer("alice", "f_0.gif", 2)
	bob := w.AddPlayer("bob", "m_1.gif", 2)
	eve := w.AddPlayer("eve", "f_2.gif", 2)

	// Drain join system logs
	_, _, _ = w.BuildSnapshotFor(0, alice)
	_, _, _ = w.BuildSnapshotFor(0, bob)
	_, _, _ = w.BuildSnapshotFor(0, eve)

	// 1. Public chat reaches all players
	w.SendChat(alice, "public", "大家好，准备开局！")
	_, logsA, _ := w.BuildSnapshotFor(1, alice)
	_, logsB, _ := w.BuildSnapshotFor(1, bob)
	_, logsE, _ := w.BuildSnapshotFor(1, eve)
	hasChan := func(logs []protocol.LogEventPayload, ch string) bool {
		for _, lg := range logs {
			if lg.Channel == ch {
				return true
			}
		}
		return false
	}
	if !hasChan(logsA, "chat_public") || !hasChan(logsB, "chat_public") || !hasChan(logsE, "chat_public") {
		t.Fatalf("expected public chat delivered to all 3 players")
	}

	// 2. Create & join password-protected team
	w.CreateTeam(alice, "Alpha", "1234")
	w.JoinTeam(bob, "Alpha", "wrong")
	bCopy, _ := w.GetActorCopy(bob)
	if bCopy.TeamID != "" {
		t.Fatalf("expected wrong password to reject JoinTeam")
	}
	w.JoinTeam(bob, "Alpha", "1234")
	aCopy, _ := w.GetActorCopy(alice)
	bCopy, _ = w.GetActorCopy(bob)
	if aCopy.TeamID != "Alpha" || bCopy.TeamID != "Alpha" || aCopy.SP != 350 || bCopy.SP != 380 {
		t.Fatalf("expected Alpha team & SP costs 350/380, got team=%q/%q sp=%d/%d", aCopy.TeamID, bCopy.TeamID, aCopy.SP, bCopy.SP)
	}

	// 3. Team chat only reaches team members, not Eve
	w.SendChat(alice, "team", "集合推精英！")
	_, logsA, _ = w.BuildSnapshotFor(2, alice)
	_, logsB, _ = w.BuildSnapshotFor(2, bob)
	_, logsE, _ = w.BuildSnapshotFor(2, eve)
	if !hasChan(logsA, "chat_team") || !hasChan(logsB, "chat_team") || hasChan(logsE, "chat_team") {
		t.Fatalf("expected team chat only for alice & bob, logsA=%v logsB=%v logsE=%v", logsA, logsB, logsE)
	}

	// 4. Friendly fire protection + teammate snapshot
	snapA, _, _ := w.BuildSnapshotFor(3, alice)
	if len(snapA.Teammates) != 1 || snapA.Teammates[0].Name != "bob" {
		t.Fatalf("expected alice Teammates to include bob, got %+v", snapA.Teammates)
	}
	w.SetInput(alice, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(4)
	bCopy, _ = w.GetActorCopy(bob)
	eCopy, _ := w.GetActorCopy(eve)
	if bCopy.HP != bCopy.MaxHP || eCopy.HP >= eCopy.MaxHP {
		t.Fatalf("expected friendly fire blocked on teammate bob (hp=%d/%d) while hitting eve (hp=%d/%d)",
			bCopy.HP, bCopy.MaxHP, eCopy.HP, eCopy.MaxHP)
	}

	// 5. Leaving team & combo phase restriction
	w.LeaveTeam(bob)
	w.LeaveTeam(alice)
	if len(w.MatchSnapshot().Teams) != 0 {
		t.Fatalf("expected empty team disbanded, remaining=%v", w.MatchSnapshot().Teams)
	}
	w.AdvanceRestrictionStage(alice) // 1禁
	w.AdvanceRestrictionStage(alice) // 2禁 (combo)
	w.CreateTeam(alice, "LateSquad", "pass")
	aCopy, _ = w.GetActorCopy(alice)
	if aCopy.TeamID != "" {
		t.Fatalf("expected CreateTeam blocked during 2禁+ combo phase")
	}
}

func TestFixedBagSlotsSmartPickupSwapAndAfkKill(t *testing.T) {
	gd := loadTestData(t)
	room := engine.NewRoom("afk-bag-room", gd)
	sub, _ := room.JoinOrResume("", 77, "挂机测试者", "f_1.gif", 2)
	p := sub.ActorID
	room.Sim.DrainExpiredActors()

	// Drain initial log and fill slots 2..7
	_, _, _ = room.Sim.BuildSnapshotFor(0, p)
	for i := 0; i < 6; i++ {
		if i < 4 { // player already starts with 2 items ([2],[3]) -> add 4 ground pickups
			room.Sim.Interact(p)
		}
	}
	// Spawn two explicit ground items right at player's feet (30,30)
	room.Sim.Interact(p) // ensure slot check
	snap0, _, _ := room.Sim.BuildSnapshotFor(1, p)
	_ = snap0

	// Drop middle slot 3 and verify slot numbers remain pinned (non-shifting!)
	room.Sim.DropBagSlot(p, 3)
	snap1, _, _ := room.Sim.BuildSnapshotFor(2, p)
	foundSlot2, foundSlot3 := false, false
	for _, bi := range snap1.Inventory {
		if bi.Slot == 2 {
			foundSlot2 = true
		}
		if bi.Slot == 3 {
			foundSlot3 = true
		}
	}
	if !foundSlot2 || foundSlot3 {
		t.Fatalf("expected fixed bag slots without shifting after dropping [3], inv=%+v", snap1.Inventory)
	}

	// Swap [2] -> [5] (empty slot), then verify [5] is occupied and [2] is empty
	room.Sim.SwapBagSlots(p, 2, 5)
	snap2, _, _ := room.Sim.BuildSnapshotFor(3, p)
	slot2After, slot5After := false, false
	for _, bi := range snap2.Inventory {
		if bi.Slot == 2 {
			slot2After = true
		}
		if bi.Slot == 5 {
			slot5After = true
		}
	}
	if slot2After || !slot5After {
		t.Fatalf("expected SwapBagSlots(2->5) to vacate [2] and populate [5], inv=%+v", snap2.Inventory)
	}

	// PickupGroundItem smart auto (targetSlot=0) fills lowest empty slot [2], and full bag refuses auto-overwrite
	room.Sim.Interact(p) // pick up dropped item back into lowest empty slot
	snap3, _, _ := room.Sim.BuildSnapshotFor(4, p)
	hasSlot2Back := false
	for _, bi := range snap3.Inventory {
		if bi.Slot == 2 {
			hasSlot2Back = true
		}
	}
	if !hasSlot2Back {
		t.Fatalf("expected Interact to place picked item into lowest empty slot [2], inv=%+v", snap3.Inventory)
	}

	// Keep match open beyond 15 minutes (simulating longer room cadence) and verify 15-min AFK kill spawns corpse & purges actor
	room.Sim.Match.RestrictSec = 1000
	room.DetachToLobby(sub)
	st := room.SessionStatus(sub.SessionToken)
	if !st.Active || !st.AwayInLobby || !st.Alive || st.DisconnectLeftSec < 899 {
		t.Fatalf("expected active AFK status with ~900s timer, got %+v", st)
	}

	// Advance 901 seconds -> should trigger 15-min AFK kill
	for i := 0; i < 901*engine.TickRate; i++ {
		room.Step()
	}
	if room.Sim.HasActor(p) {
		t.Fatalf("expected actor %d to be executed and purged after 15-min lobby AFK", p)
	}
	stEnd := room.SessionStatus(sub.SessionToken)
	if stEnd.Active {
		t.Fatalf("expected session status inactive after AFK execution, got %+v", stEnd)
	}
}
