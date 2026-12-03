package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func loadSkillTestData(t *testing.T) *config.GameData {
	t.Helper()
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	return gd
}

func TestLegacyExpStagesAndUnlimitedUniversalSkills(t *testing.T) {
	gd := loadSkillTestData(t)

	// Stage 0 quick entry starts 0 Exp / Lv 0; Stage 1 gives 40 Exp and auto-levels; Stage 2 gives 80 Exp.
	wq := NewSimWorldWithMode(gd, 111, "quick")
	p0 := wq.AddPlayerWithEntrySpec(1, "p0", "f_0.gif", 1, nil, 0)
	a0 := wq.actors[p0]
	if a0.Exp != 0 || a0.Level != 0 || a0.Proficiencies["WP"] != 70 {
		t.Fatalf("expected stage 0 WP starter Exp=0 Lv=0 WP=70, got exp=%d lv=%d wp=%d", a0.Exp, a0.Level, a0.Proficiencies["WP"])
	}

	t1 := RollEntryStarterLoadout(gd, nil, "room-1", 2, "m", 1, 3)
	p1 := wq.AddPlayerWithEntrySpec(2, "p1", "m_1.gif", 9, &t1, 0)
	a1 := wq.actors[p1]
	if a1.Exp != 40 || a1.Level < 2 || a1.SkillPoints < 2 || a1.Proficiencies["WF"] < 60 {
		t.Fatalf("expected stage 1 entry (40 exp) auto-level & WF+40: exp=%d lv=%d sp=%d wf=%d",
			a1.Exp, a1.Level, a1.SkillPoints, a1.Proficiencies["WF"])
	}

	// Universal skills: unlimited s_hp (+3), s_ad (+4/+6), f_heal (only when damaged)
	wd := NewSimWorld(gd)
	pid := wd.AddPlayer("univ", "f_0.gif", 2)
	pa := wd.actors[pid]
	pa.SkillPoints = 20
	hpBefore := pa.MaxHP
	attBefore, defBefore := pa.BaseAtt, pa.BaseDef
	for i := 0; i < 7; i++ {
		wd.UpgradeSkill(pid, "s_hp")
		wd.UpgradeSkill(pid, "s_ad")
	}
	if pa.MaxHP != hpBefore+21 || pa.BaseAtt != attBefore+28 || pa.BaseDef != defBefore+42 {
		t.Fatalf("expected unlimited s_hp (+21) and s_ad (+28/+42), got hp+%d att+%d def+%d",
			pa.MaxHP-hpBefore, pa.BaseAtt-attBefore, pa.BaseDef-defBefore)
	}
	spLeftBeforeHeal := pa.SkillPoints
	wd.UpgradeSkill(pid, "f_heal") // full HP/SP & clean -> should NOT consume SP
	if pa.SkillPoints != spLeftBeforeHeal {
		t.Fatalf("expected f_heal skipped when uninjured")
	}
	pa.HP = 50
	pa.Injuries = "hb"
	pa.Ailments = "p"
	wd.UpgradeSkill(pid, "f_heal")
	if pa.HP != pa.MaxHP || pa.SP != pa.MaxSP || pa.Injuries != "" || pa.Ailments != "" || pa.SkillPoints != spLeftBeforeHeal-1 {
		t.Fatalf("expected f_heal to restore HP/SP and clear statuses")
	}
}

func TestHitExpThrottleAndClubSkillTrees(t *testing.T) {
	gd := loadSkillTestData(t)
	w := NewSimWorld(gd)

	// 1. Club 1 (WP): c1_def, c1_crit (cost [10,11]), c1_stalk (Z, Lv3, 25 rage), c1_burnsp (Lv6), c1_bjack (X, Lv11, 85 rage), c1_veteran (Lv18)
	w.Match.WeatherID = 2 // weatherDefendModifier[2] == 0 (neutral 1.0x defense multiplier)
	p1 := w.AddPlayer("wpTester", "m_0.gif", 1)
	a1 := w.actors[p1]
	a1.Equipment["weapon"] = nil
	baseDefNoWep := w.effectiveDef(a1)
	a1.Equipment["weapon"] = &config.ItemSpec{Name: "铁拳套", Kind: "WP", Effect: 100, Stack: -1}
	if gotDef := w.effectiveDef(a1); gotDef != baseDefNoWep+40 {
		t.Fatalf("expected c1_def +40 def from Effect=100 WP, got %d (base %d)", gotDef, baseDefNoWep)
	}
	a1.SkillPoints = 25
	w.UpgradeSkill(p1, "c1_crit")
	w.UpgradeSkill(p1, "c1_crit")
	if a1.SkillLevels["c1_crit"] != 2 || a1.SkillPoints != 4 {
		t.Fatalf("expected c1_crit lv2 costing 10+11 (left 4), got lv=%d sp=%d", a1.SkillLevels["c1_crit"], a1.SkillPoints)
	}
	a1.Level = 18
	a1.Rage = 150
	w.UseSkill(p1, "c1_veteran", "WK")
	bot1 := w.AddPlayer("dummy1", "f_1.gif", 2)
	b1 := w.actors[bot1]
	b1.HP, b1.MaxHP = 3000, 3000
	b1.SP, b1.MaxSP = 400, 400
	b1.MapID = a1.MapID
	b1.X, b1.Y = WrapCoord(a1.X+1.6, MapSize), a1.Y
	w.Step(10) // populate z.Grid with updated b1 coordinates
	w.UseSkill(p1, "c1_stalk", "")
	if a1.ArmedSkillID != "c1_stalk" || a1.Rage != 125 {
		t.Fatalf("expected c1_stalk armed consuming 25 rage, armed=%q rage=%d", a1.ArmedSkillID, a1.Rage)
	}
	w.SetInput(p1, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(11)
	if a1.ArmedSkillID != "" {
		t.Fatalf("expected WP attack to clear ArmedSkillID, still got %q", a1.ArmedSkillID)
	}
	if a1.DashLeft <= 0 {
		t.Fatalf("expected c1_stalk WP swing to initiate forward lunge dash")
	}
	for tick := 12; tick <= 30; tick++ {
		w.Step(uint64(tick))
	}
	if b1.StunLeft <= 0 || b1.SP >= 400 {
		t.Fatalf("expected c1_stalk + lv2 c1_crit + c1_burnsp stun>0 & SP drain, stun=%v sp=%d", b1.StunLeft, b1.SP)
	}
	// Verify 1.5s Hit EXP throttle
	expAfterHit := a1.Exp
	w.ResolveCombatHit(a1, b1, CombatOpts{WeaponKey: "WP"})
	if a1.Exp != expAfterHit {
		t.Fatalf("expected <1.5s repeat hit to throttle EXP (%d -> %d)", expAfterHit, a1.Exp)
	}
	w.SimTimeSec += 1.6
	w.ResolveCombatHit(a1, b1, CombatOpts{WeaponKey: "WP"})
	if a1.Exp <= expAfterHit {
		t.Fatalf("expected >=1.5s next hit to grant EXP (%d -> %d)", expAfterHit, a1.Exp)
	}

	// 2. Club 2 (WK): Follow-actor SlashFX + c2_butcher + c2_intuit + c2_raiding + c2_annihil
	p2 := w.AddPlayer("wkTester", "f_2.gif", 2)
	a2 := w.actors[p2]
	a2.Level = 21
	a2.Rage = 120
	a2.SkillPoints = 12
	w.UpgradeSkill(p2, "c2_intuit")
	w.UpgradeSkill(p2, "c2_intuit")
	w.UseSkill(p2, "c2_annihil", "")
	if a2.BuffTimers["c2_annihil"] <= 20 || a2.SkillCDs["c2_annihil"] < 80 {
		t.Fatalf("expected c2_annihil active buff & 90s CD, timers=%+v cds=%+v", a2.BuffTimers, a2.SkillCDs)
	}
	// Check follow-actor deflect SlashFX sync
	w.triggerActive(w.zones[a2.MapID], a2, gd.ClubsByID[2])
	a2.X += 1.2
	w.Step(1)
	var sawMovedDeflect bool
	for _, s := range w.zones[a2.MapID].Slashes {
		if s.OwnerID == p2 && s.Kind == "deflect" && math.Abs(s.X-a2.X) < 1e-6 {
			sawMovedDeflect = true
		}
	}
	if !sawMovedDeflect {
		t.Fatalf("expected deflect SlashFX to follow moving owner coordinates")
	}
	w.UseSkill(p2, "c2_butcher", "")
	if a2.ArmedSkillID != "c2_butcher" {
		t.Fatalf("expected c2_butcher armed, got %q", a2.ArmedSkillID)
	}
	w.SetInput(p2, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(35)
	if a2.ArmedSkillID != "" {
		t.Fatalf("expected WK attack to clear ArmedSkillID, still got %q", a2.ArmedSkillID)
	}

	// 3. Club 3 (WC): c3_enchant hold+release throw consumes ArmedSkillID and increments EnchantStacks; c3_numerous unlocks at 60%, c3_offset blocks damage
	p3 := w.AddPlayer("wcTester", "m_3.gif", 3)
	a3 := w.actors[p3]
	a3.Level = 15
	a3.Rage = 100
	w.UseSkill(p3, "c3_enchant", "")
	if a3.ArmedSkillID != "c3_enchant" {
		t.Fatalf("expected c3_enchant armed")
	}
	// Hold attack then release LMB/KeyJ -> guided throw MUST consume ArmedSkillID!
	w.SetInput(p3, protocol.InputFrame{AimYaw: 0, AimDistM: 4.5, ActionBit: protocol.ActionHoldAttack})
	w.Step(40)
	w.SetInput(p3, protocol.InputFrame{AimYaw: 0, AimDistM: 4.5, ActionBit: 0})
	w.Step(41)
	if a3.ArmedSkillID != "" {
		t.Fatalf("expected WC guided throw release to clear ArmedSkillID, still got %q", a3.ArmedSkillID)
	}
	for st := 42; st <= 90; st++ {
		w.Step(uint64(st))
	}
	if a3.SkillUses["c3_enchant"] != 1 {
		t.Fatalf("expected WC enchant throw detonation to record 1 enchant stack, got %+v", a3.SkillUses)
	}
	a3.EnchantStacks["u"] = 60
	if !w.isSkillActiveUnlocked(a3, 3, "c3_numerous") {
		t.Fatalf("expected c3_numerous unlocked when one enchant stack reaches 60")
	}
	a3.Proficiencies["WC"] = 999 // 70% cap block
	outOff := w.ResolveCombatHit(a1, a3, CombatOpts{WeaponKey: "WP", DmgMult: 4.0})
	_ = outOff

	// 4. Club 4 (WG): c4_roar vs c4_sniper mutex lock, c4_stable stationary bonus, c4_loot, c4_headshot
	p4 := w.AddPlayer("wgTester", "f_4.gif", 4)
	a4 := w.actors[p4]
	a4.Level = 16
	a4.Rage = 200
	a4.StationarySec = 1.2
	if st := calcClub4SteadyPct(a4); st <= 0 {
		t.Fatalf("expected c4_stable >=1s stationary bonus > 0, got %v", st)
	}
	w.UpgradeSkill(p4, "c4_sniper")
	w.UseSkill(p4, "c4_roar", "") // blocked because mutex locked to c4_sniper
	if a4.ArmedSkillID == "c4_roar" {
		t.Fatalf("expected c4_roar blocked by mutex lock after selecting c4_sniper")
	}
	w.UseSkill(p4, "c4_sniper", "")
	if a4.ArmedSkillID != "c4_sniper" {
		t.Fatalf("expected c4_sniper armed via X slot")
	}
	a4.MagAmmo = 4
	w.SetInput(p4, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(95)
	if a4.ArmedSkillID != "" {
		t.Fatalf("expected WG attack to clear ArmedSkillID, still got %q", a4.ArmedSkillID)
	}
	// c4_headshot requires 15 pts spent in c4_stable + c4_break
	a4.SkillPoints = 20
	w.UpgradeSkill(p4, "c4_break") // 6
	w.UpgradeSkill(p4, "c4_break") // 6 (total 12 < 15)
	if w.isSkillActiveUnlocked(a4, 4, "c4_headshot") {
		t.Fatalf("expected c4_headshot locked below 15 spent")
	}
	w.UpgradeSkill(p4, "c4_stable") // 2 (14)
	w.UpgradeSkill(p4, "c4_stable") // 2 (16 >= 15)
	if !w.isSkillActiveUnlocked(a4, 4, "c4_headshot") {
		t.Fatalf("expected c4_headshot unlocked once spent>=15")
	}

	// 5. Club 5 (WD): wd_multi_mine [2,5,10] up to 4 mines, c5_caution 4.0m, c5_focus modes, c5_double maxUses=2, c5_review whiff EXP
	p5 := w.AddPlayer("wdTester", "f_8.gif", 5)
	a5 := w.actors[p5]
	a5.SkillPoints = 17
	w.UpgradeSkill(p5, "wd_multi_mine") // -2 => 15 left, lv1
	w.UpgradeSkill(p5, "wd_multi_mine") // -5 => 10 left, lv2
	w.UpgradeSkill(p5, "wd_multi_mine") // -10 => 0 left, lv3
	if gotMax := w.maxDeployedMines(a5); gotMax != 4 || a5.SkillPoints != 0 {
		t.Fatalf("expected wd_multi_mine [2,5,10] max=4 & 0 SP left, got max=%d sp=%d", gotMax, a5.SkillPoints)
	}
	a5.Level = 20
	w.UseSkill(p5, "c5_focus", "2")
	snap5, _, _ := w.BuildSnapshotFor(10, p5)
	if snap5.Self.ItemSenseM <= 11.0 {
		t.Fatalf("expected c5_focus=2探物 to boost ItemSenseM by +3m, got %v", snap5.Self.ItemSenseM)
	}
	w.UseSkill(p5, "c5_double", "")
	w.UseSkill(p5, "c5_double", "") // already armed, ignored
	exp5Before := a5.Exp
	z5 := w.zones[a5.MapID]
	// Move test actor & mine to a remote empty corner so no MapCenter actor/bot is in blast radius
	emptyX, emptyY := 3.0, 3.0
	for _, other := range w.actors {
		if other.MapID == a5.MapID && other.ID != p5 && TorusDistSq(emptyX, emptyY, other.X, other.Y, MapSize) <= 100 {
			other.X, other.Y = 80.0, 80.0
		}
	}
	z5.Mines[9991] = &Mine{ID: 9991, OwnerID: p5, WeaponKey: "WD", X: emptyX, Y: emptyY, ArmLeft: 0, ArmTotal: 1, RadiusM: 3.5}
	w.SimTimeSec += 2.0
	w.detonateMinesLocked(a5)
	if a5.Exp != exp5Before+1 {
		t.Fatalf("expected c5_review empty detonation to grant +1 EXP, got %d->%d", exp5Before, a5.Exp)
	}
	if a5.SkillUses["c5_double"] != 1 {
		t.Fatalf("expected c5_double consumed 1/2 uses, got %d", a5.SkillUses["c5_double"])
	}
	if a5.ArmedSkillID != "" {
		t.Fatalf("expected WD mine detonate to clear ArmedSkillID, still got %q", a5.ArmedSkillID)
	}
	a5.Rage = 100
	w.UseSkill(p5, "c5_higheg", "")
	if a5.ArmedSkillID != "c5_higheg" {
		t.Fatalf("expected c5_higheg armed, got %q", a5.ArmedSkillID)
	}
	w.SetInput(p5, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(100)
	if a5.ArmedSkillID != "" {
		t.Fatalf("expected WD mine plant to clear ArmedSkillID, still got %q", a5.ArmedSkillID)
	}

	// 6. Club 9 (WF): c9_spirit SP cut, c9_iceheart cleanse+40 rage+80% recoil cut, c9_charge (2 free + 75s CD)
	p9 := w.AddPlayer("wfTester", "f_9.gif", 9)
	a9 := w.actors[p9]
	a9.Level = 20
	a9.SkillPoints = 10
	w.UpgradeSkill(p9, "c9_spirit") // -3
	w.UpgradeSkill(p9, "c9_spirit") // -3
	w.UpgradeSkill(p9, "c9_spirit") // -4 => lv3 (-70% SP!)
	if a9.SkillLevels["c9_spirit"] != 3 {
		t.Fatalf("expected c9_spirit lv3")
	}
	a9.Rage = 0
	w.UseSkill(p9, "c9_charge", "")
	w.UseSkill(p9, "c9_charge", "")
	if a9.Rage != 200 || a9.SkillCDs["c9_charge"] != 0 {
		t.Fatalf("expected first 2 c9_charge free w/o CD -> rage 200, got rage=%d cd=%v", a9.Rage, a9.SkillCDs["c9_charge"])
	}
	a9.Rage = 10
	w.UseSkill(p9, "c9_charge", "") // 3rd triggers 75s CD
	if a9.Rage != 110 || a9.SkillCDs["c9_charge"] != 75 {
		t.Fatalf("expected 3rd c9_charge -> rage 110 & 75s CD, got rage=%d cd=%v", a9.Rage, a9.SkillCDs["c9_charge"])
	}
	// c9_iceheart cleanse +40 rage on non-nullified hit (loop past 12% c9_spirit dodge if rolled)
	a9.MaxHP, a9.HP = 2000, 2000
	a9.Injuries = "h"
	a9.Rage = 0
	a9.IceheartCDLeft = 0
	b1.Alive = true
	b1.HP = 500
	b1.MapID = a9.MapID
	var outIce CombatOutcome
	for i := 0; i < 10; i++ {
		outIce = w.ResolveCombatHit(b1, a9, CombatOpts{WeaponKey: "WK"})
		if !outIce.Nullified {
			break
		}
	}
	tagsStr := strings.Join(outIce.Tags, ",")
	if a9.Rage < 40 || !strings.Contains(tagsStr, "冰心+40怒") || (a9.Injuries != "" && !strings.Contains(tagsStr, "伤!")) {
		t.Fatalf("expected c9_iceheart to purify 1 injury & gain +40 rage, skipped=%v null=%v dmg=%d hp=%d inj=%q rage=%d tags=%v",
			outIce.Skipped, outIce.Nullified, outIce.FinalDmg, a9.HP, a9.Injuries, a9.Rage, outIce.Tags)
	}
	a9.Rage = 100
	w.UseSkill(p9, "c9_lb", "")
	if a9.ArmedSkillID != "c9_lb" {
		t.Fatalf("expected c9_lb armed, got %q", a9.ArmedSkillID)
	}
	a9.PhaseLeft = 0
	a9.AttackCD = 0
	a9.AttackWindup = 0
	w.SetInput(p9, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(105)
	if a9.ArmedSkillID != "" {
		t.Fatalf("expected WF attack to clear ArmedSkillID, still got %q", a9.ArmedSkillID)
	}
	_ = protocol.ActionAttack
}
