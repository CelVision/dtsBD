package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func equipCatalogItemP6(t *testing.T, gd *config.GameData, name, kind string, flags ...string) *config.ItemSpec {
	t.Helper()
	for _, tmpl := range gd.Templates {
		if tmpl.Name == name && (kind == "" || tmpl.Kind == kind) {
			if len(flags) > 0 {
				allMatch := true
				for _, rf := range flags {
					found := false
					for _, tf := range tmpl.Flags {
						if tf == rf {
							found = true
							break
						}
					}
					if !found {
						allMatch = false
						break
					}
				}
				if !allMatch {
					continue
				}
			}
			inst := tmpl.NewInstance()
			return &inst
		}
	}
	t.Fatalf("catalog weapon not found: name=%q kind=%q flags=%v", name, kind, flags)
	return nil
}

func newOpenArenaWorldP6(t *testing.T) *SimWorld {
	t.Helper()
	gd := loadCombatTestData(t)
	w := NewSimWorld(gd)
	for _, z := range w.zones {
		z.Obstacles = nil
	}
	return w
}

func spawnDummyActorP6(w *SimWorld, name string, clubID int, x, y float64, hp int) *Actor {
	id := w.AddPlayer(name, "f_1.gif", clubID)
	a := w.actors[id]
	a.X = WrapCoord(x, MapSize)
	a.Y = WrapCoord(y, MapSize)
	a.MaxHP, a.HP = hp, hp
	a.MaxSP, a.SP = 1000, 1000
	a.StanceIdx = 1 // combat
	if z := w.zones[a.MapID]; z != nil {
		z.Grid.Insert(a.ID, a.X, a.Y)
	}
	return a
}

func setEquippedWeaponP6(w *SimWorld, a *Actor, it *config.ItemSpec) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	cp := it.Clone()
	_ = cp.Compile()
	a.Equipment["weapon"] = &cp
	w.resetWeaponRuntimeLocked(a, w.equippedWeaponKey(a))
}

func TestPhase6CatalogWeaponClassParity(t *testing.T) {
	gd := loadCombatTestData(t)
	if len(gd.Templates) == 0 {
		t.Fatalf("expected loaded templates")
	}
	for _, tmpl := range gd.Templates {
		if len(tmpl.Kind) > 0 && tmpl.Kind[0] == 'W' && tmpl.WeaponClass == "" {
			t.Fatalf("weapon template %q (%s) missing weaponClass", tmpl.Name, tmpl.TemplateID)
		}
		if tmpl.WeaponClass == "wg_burst" {
			hasR := false
			for _, f := range tmpl.Flags {
				if f == "r" {
					hasR = true
					break
				}
			}
			if !hasR {
				t.Fatalf("wg_burst gun template %q (%s) missing required 'r' flag: flags=%v", tmpl.Name, tmpl.TemplateID, tmpl.Flags)
			}
		}
	}
	if hSemi := equipCatalogItemP6(t, gd, "火绳枪", "WG", "n"); hSemi.WeaponClass != "wg_semi" {
		t.Fatalf("火绳枪 [n] weaponClass = %q, want wg_semi", hSemi.WeaponClass)
	}
	if hGas := equipCatalogItemP6(t, gd, "火绳枪", "WG", "u"); hGas.WeaponClass != "wg_gas" {
		t.Fatalf("火绳枪 [u] weaponClass = %q, want wg_gas", hGas.WeaponClass)
	}
	if w := equipCatalogItemP6(t, gd, "QBZ95 Burst Fire", "WG"); w.WeaponClass != "wg_semi" {
		t.Fatalf("QBZ95 Burst Fire (no 'r') weaponClass = %q, want wg_semi", w.WeaponClass)
	}
	if w := equipCatalogItemP6(t, gd, "QBZ95", "WG"); w.WeaponClass != "wg_burst" {
		t.Fatalf("QBZ95 ('r') weaponClass = %q, want wg_burst", w.WeaponClass)
	}
	if w := equipCatalogItemP6(t, gd, "格林多管激光炮", "WG"); w.WeaponClass != "wg_laser" {
		t.Fatalf("格林多管激光炮 weaponClass = %q, want wg_laser", w.WeaponClass)
	}
	if w := equipCatalogItemP6(t, gd, "燃素加农炮『爆炎』MK-II", "WG"); w.WeaponClass != "wg_cannon" {
		t.Fatalf("燃素加农炮『爆炎』MK-II weaponClass = %q, want wg_cannon", w.WeaponClass)
	}
	if w := equipCatalogItemP6(t, gd, "日符「Royal Flare」-劣", "WF"); w.WeaponClass != "wf_straight_orb" || w.Barrage == nil {
		t.Fatalf("日符「Royal Flare」-劣 weaponClass=%q barrage=%+v, want wf_straight_orb", w.WeaponClass, w.Barrage)
	}
	if w := equipCatalogItemP6(t, gd, "「栗子球」★1", ""); w.WeaponClass != "wc_flat" {
		t.Fatalf("「栗子球」★1 weaponClass=%q, want wc_flat", w.WeaponClass)
	}
}

func TestPhase6WNMoveSpeedAndWJScopeVulnSpeed(t *testing.T) {
	w := newOpenArenaWorldP6(t)
	gd := w.gd

	aWN := spawnDummyActorP6(w, "wnUser", 1, 20, 20, 5000)
	aWK := spawnDummyActorP6(w, "wkUser", 2, 20, 40, 5000)
	setEquippedWeaponP6(w, aWN, gd.NewUnarmedWeapon())

	w.SetInput(aWN.ID, protocol.InputFrame{MoveX: 1})
	w.SetInput(aWK.ID, protocol.InputFrame{MoveX: 1})
	w.Step(1)
	if math.Abs((aWN.CurrentSpeed-aWK.CurrentSpeed)-0.3) > 0.05 {
		t.Fatalf("expected WN speed (+0.3m/s over WK): wn=%v wk=%v", aWN.CurrentSpeed, aWK.CurrentSpeed)
	}

	// WJ -30% move speed, +30% incoming vuln, 1.0m cursor telescope fog reveal
	aWJ := spawnDummyActorP6(w, "wjSniper", 4, 20, 60, 5000)
	setEquippedWeaponP6(w, aWJ, equipCatalogItemP6(t, gd, "『巴雷特M82A1』", "WJ"))
	w.SetInput(aWJ.ID, protocol.InputFrame{MoveX: 1, AimYaw: 0, AimDistM: 18.0})
	w.Step(2)
	if math.Abs(aWJ.CurrentSpeed/aWK.CurrentSpeed-0.70) > 0.05 {
		t.Fatalf("expected WJ speed = 0.70x WK, got wj=%v wk=%v ratio=%v", aWJ.CurrentSpeed, aWK.CurrentSpeed, aWJ.CurrentSpeed/aWK.CurrentSpeed)
	}
	sWJ, _, _ := w.BuildSnapshotFor(2, aWJ.ID)
	if sWJ.Self.ScopeFogRadiusM != 1.0 {
		t.Fatalf("expected WJ ScopeFogRadiusM=1.0, got %v", sWJ.Self.ScopeFogRadiusM)
	}

	// Verify WJ +30% incoming phys vuln (1.30x vs normal 1.0x)
	wV, attV, defV := newCombatTestDuelWorld(t, 2, 4)
	defV.Equipment["weapon"] = equipCatalogItemP6(t, gd, "『巴雷特M82A1』", "WJ")
	wN, attN, defN := newCombatTestDuelWorld(t, 2, 2)
	outV := wV.ResolveCombatHit(attV, defV, CombatOpts{WeaponKey: "WK"})
	outN := wN.ResolveCombatHit(attN, defN, CombatOpts{WeaponKey: "WK"})
	ratio := float64(outV.PhysicalDmg) / float64(maxInt(1, outN.PhysicalDmg))
	if ratio < 1.24 || ratio > 1.36 {
		t.Fatalf("expected WJ incoming physical dmg ratio ~1.30, got %.3f (%d vs %d)", ratio, outV.PhysicalDmg, outN.PhysicalDmg)
	}

	// Place enemy 18m east of aWJ: visible inside 1.0m cursor scope circle, hidden when aiming west
	targetScope := spawnDummyActorP6(w, "scopeTarget", 2, aWJ.X+18.0, aWJ.Y, 5000)
	w.SetInput(aWJ.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 18.0})
	w.Step(3)
	snapIn, _, _ := w.BuildSnapshotFor(3, aWJ.ID)
	foundIn := false
	for _, act := range snapIn.Actors {
		if act.ID == targetScope.ID {
			foundIn = true
		}
	}
	if !foundIn {
		t.Fatalf("expected WJ 1.0m telescope at cursor (18m) to reveal target beyond normal vision")
	}
	w.SetInput(aWJ.ID, protocol.InputFrame{AimYaw: math.Pi, AimDistM: 18.0})
	w.Step(4)
	snapOut, _, _ := w.BuildSnapshotFor(4, aWJ.ID)
	for _, act := range snapOut.Actors {
		if act.ID == targetScope.ID {
			t.Fatalf("expected target outside 1.0m telescope circle to be hidden in fog")
		}
	}

	// Regular weapon with 'd' flag triggers mini_explosion VFX + explosion SoundPing on hit
	deagle := equipCatalogItemP6(t, gd, "★沙漠之鹰★", "WG")
	deagle.Stack = 6
	setEquippedWeaponP6(w, aWJ, deagle)
	aWJ.X, aWJ.Y = 45, 45
	_ = spawnDummyActorP6(w, "dTarget", 2, 48.0, 45, 8000)
	w.SetInput(aWJ.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	seenMiniBlast, seenExpPing := false, false
	for st := uint64(5); st <= 12; st++ {
		if st > 5 {
			w.SetInput(aWJ.ID, protocol.InputFrame{})
		}
		w.Step(st)
		sn, _, _ := w.BuildSnapshotFor(st, aWJ.ID)
		for _, s := range sn.Slashes {
			if s.Kind == "mini_explosion" {
				seenMiniBlast = true
			}
		}
		for _, sp := range sn.SoundPings {
			if sp.Kind == "explosion" {
				seenExpPing = true
			}
		}
	}
	if !seenMiniBlast || !seenExpPing {
		t.Fatalf("expected 'd' pistol hit to emit mini_explosion VFX (%v) + explosion SoundPing (%v)", seenMiniBlast, seenExpPing)
	}
}

func TestPhase6WPSubclassesAndWKSubclasses(t *testing.T) {
	gd := loadCombatTestData(t)

	// 1. wp_gauntlet: uncharged tap deals ~70% & NO dash; full charge dashes ~1.5m & deals 100%
	wG := newOpenArenaWorldP6(t)
	aG := spawnDummyActorP6(wG, "gauntlet", 1, 20, 20, 5000)
	setEquippedWeaponP6(wG, aG, equipCatalogItemP6(t, gd, "☆电击器☆", "WP"))
	bG := spawnDummyActorP6(wG, "dummyG", 2, 20.9, 20, 10000)
	startX := aG.X
	wG.SetInput(aG.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wG.Step(1)
	tapDmg := 10000 - bG.HP
	if math.Abs(aG.X-startX) > 0.05 || tapDmg <= 0 {
		t.Fatalf("expected wp_gauntlet tap not to dash and deal >0 dmg: dx=%v dmg=%d", aG.X-startX, tapDmg)
	}
	for st := uint64(2); st <= 35; st++ {
		wG.SetInput(aG.ID, protocol.InputFrame{})
		wG.Step(st)
	}
	bG.HP = 10000
	beforeX := aG.X
	for st := uint64(36); st <= 50; st++ {
		wG.SetInput(aG.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionHoldAttack})
		wG.Step(st)
	}
	if !aG.IsAtkCharging || aG.AtkChargeElapsed < 0.39 {
		t.Fatalf("expected wp_gauntlet full charge, charging=%v elapsed=%v", aG.IsAtkCharging, aG.AtkChargeElapsed)
	}
	wG.SetInput(aG.ID, protocol.InputFrame{AimYaw: 0, ActionBit: 0})
	wG.Step(51)
	dashDmg := 10000 - bG.HP
	if aG.X-beforeX < 1.2 || dashDmg <= tapDmg {
		t.Fatalf("expected wp_gauntlet charge dash >=1.2m (got %v) and full dmg (%d > tap %d)", aG.X-beforeX, dashDmg, tapDmg)
	}

	// 2. wp_whip: full charge hits outer ring >0.9m and skips inner vacuum <=0.5m
	wW := newOpenArenaWorldP6(t)
	aW := spawnDummyActorP6(wW, "whip", 1, 20, 20, 5000)
	setEquippedWeaponP6(wW, aW, equipCatalogItemP6(t, gd, "阳炎之怒", "WP"))
	bNear := spawnDummyActorP6(wW, "near", 2, 20.45, 20, 5000)
	bFar := spawnDummyActorP6(wW, "far", 2, 22.1, 20, 5000)
	for st := uint64(1); st <= 16; st++ {
		wW.SetInput(aW.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionHoldAttack})
		wW.Step(st)
	}
	wW.SetInput(aW.ID, protocol.InputFrame{AimYaw: 0, ActionBit: 0})
	wW.Step(17)
	if bFar.HP >= 5000 || bNear.HP != 5000 {
		t.Fatalf("expected full-charge whip to hit outer 2.1m (%d<5000) and leave 0.45m inner vacuum untouched (%d==5000)", bFar.HP, bNear.HP)
	}

	// 3. wp_brick: full charge enables 100% next tap within 2.0s chase window
	wB := newOpenArenaWorldP6(t)
	aB := spawnDummyActorP6(wB, "brick", 1, 20, 20, 5000)
	setEquippedWeaponP6(wB, aB, equipCatalogItemP6(t, gd, "搬运之力", "WP"))
	bBrick := spawnDummyActorP6(wB, "brickDummy", 2, 21.0, 20, 10000)
	wB.SetInput(aB.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wB.Step(1)
	baseTapDmg := 10000 - bBrick.HP
	for st := uint64(2); st <= 35; st++ {
		wB.SetInput(aB.ID, protocol.InputFrame{})
		wB.Step(st)
	}
	for st := uint64(36); st <= 50; st++ {
		wB.SetInput(aB.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionHoldAttack})
		wB.Step(st)
	}
	bBrick.HP = 10000
	wB.SetInput(aB.ID, protocol.InputFrame{AimYaw: 0, ActionBit: 0})
	wB.Step(51)
	fullDmg := 10000 - bBrick.HP
	if aB.BrickChaseLeft <= 1.8 {
		t.Fatalf("expected brick 2.0s chase window after full charge, got %v", aB.BrickChaseLeft)
	}
	for st := uint64(52); st <= 80; st++ {
		wB.SetInput(aB.ID, protocol.InputFrame{})
		wB.Step(st)
	}
	bBrick.HP = 10000
	wB.SetInput(aB.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wB.Step(81)
	chaseTapDmg := 10000 - bBrick.HP
	if chaseTapDmg <= baseTapDmg*3 || float64(chaseTapDmg) < float64(fullDmg)*0.70 {
		t.Fatalf("expected brick chase tap (~100%%) >> baseTap (%d) and comparable to full (%d), got %d", baseTapDmg, fullDmg, chaseTapDmg)
	}

	// 4. WK subclasses: wk_claw fastest & 1.0m short range; wk_sword 180 deg wide swing; wk_rapier long strip
	wK := newOpenArenaWorldP6(t)
	aK := spawnDummyActorP6(wK, "wkTester", 2, 20, 20, 5000)
	setEquippedWeaponP6(wK, aK, equipCatalogItemP6(t, gd, "强力猫爪！", "WK"))
	wK.SetInput(aK.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wK.Step(1)
	clawCD := aK.AttackCD
	for st := uint64(2); st <= 20; st++ {
		wK.SetInput(aK.ID, protocol.InputFrame{})
		wK.Step(st)
	}
	setEquippedWeaponP6(wK, aK, equipCatalogItemP6(t, gd, "★女王细剑★", "WK")) // wk_rapier
	wK.SetInput(aK.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wK.Step(21)
	rapierCD := aK.AttackCD
	for st := uint64(22); st <= 40; st++ {
		wK.SetInput(aK.ID, protocol.InputFrame{})
		wK.Step(st)
	}
	setEquippedWeaponP6(wK, aK, equipCatalogItemP6(t, gd, "『王国之键』", "WK")) // wk_sword 180 deg
	bSide := spawnDummyActorP6(wK, "sideTarget", 1, 20.15, 21.6, 5000) // ~85 deg lateral inside 180 deg half-circle (outside 105 deg blade)
	wK.SetInput(aK.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wK.Step(41)
	swordCD := aK.AttackCD
	if !(clawCD < rapierCD && rapierCD < swordCD) || bSide.HP >= 5000 {
		t.Fatalf("expected WK speeds claw(%v)<rapier(%v)<sword(%v) and sword 180deg hit (%d<5000)", clawCD, rapierCD, swordCD, bSide.HP)
	}
}

func TestPhase6WGOthogonalBurstWCWDDedupAndWF(t *testing.T) {
	gd := loadCombatTestData(t)

	// 1. WG: wg_laser + 'r' fires multiple follow-up beams
	wL := newOpenArenaWorldP6(t)
	aL := spawnDummyActorP6(wL, "laser", 4, 20, 20, 5000)
	setEquippedWeaponP6(wL, aL, equipCatalogItemP6(t, gd, "格林多管激光炮", "WG"))
	bL := spawnDummyActorP6(wL, "laserTarget", 2, 26, 20, 20000)
	wL.SetInput(aL.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	beamSpawns := 0
	var lastBeamRadius float64
	seenSlashes := make(map[uint64]bool)
	for st := uint64(1); st <= 14; st++ {
		if st > 1 {
			wL.SetInput(aL.ID, protocol.InputFrame{})
		}
		wL.Step(st)
		sn, _, _ := wL.BuildSnapshotFor(st, aL.ID)
		for _, sl := range sn.Slashes {
			if sl.Kind == "beam" && sl.SubKind == "wg_laser" && !seenSlashes[sl.ID] {
				seenSlashes[sl.ID] = true
				beamSpawns++
				lastBeamRadius = sl.RadiusM
			}
		}
	}
	if beamSpawns < 2 || bL.HP >= 19000 {
		t.Fatalf("expected wg_laser + 'r' to fire >=2 laser beams (got %d, lastRadius=%.2f) and damage target (HP=%d)", beamSpawns, lastBeamRadius, bL.HP)
	}

	// 2. WG: non-'r' guns (QBZ95 Burst Fire / SCAR-H / 火神炮 / 柯尔特45 / 随机数之神的泪水) stay in wg_semi and fire single shot;
	// genuine 'r' guns in wg_burst scale 2..6 hits by WG proficiency (capped at 6 & MagAmmo)
	wBu := NewSimWorld(gd)
	aBu := spawnDummyActorP6(wBu, "qbz", 4, 20, 20, 5000)
	for _, nonBurstName := range []string{"QBZ95 Burst Fire", "SCAR-H", "『120mm火神炮』", "『60mm火神炮』", "【火神炮】LV2", "★柯尔特45口径自动手枪★", "随机数之神的泪水"} {
		wNon := equipCatalogItemP6(t, gd, nonBurstName, "WG")
		if wNon.WeaponClass != "wg_semi" {
			t.Fatalf("expected non-'r' gun %q in wg_semi, got %q", nonBurstName, wNon.WeaponClass)
		}
		for _, fl := range wNon.Flags {
			if fl == "r" {
				t.Fatalf("expected %q NOT to carry fabricated 'r' flag, got %v", nonBurstName, wNon.Flags)
			}
		}
	}
	noBurst := equipCatalogItemP6(t, gd, "QBZ95 Burst Fire", "WG")
	noBurst.Stack = 30
	setEquippedWeaponP6(wBu, aBu, noBurst)
	aBu.Proficiencies["WG"] = 800
	wBu.SetInput(aBu.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wBu.Step(1)
	if aBu.PendingBurstHits != 0 {
		t.Fatalf("expected non-'r' QBZ95 Burst Fire NOT to queue burst followups, got PendingBurstHits=%d", aBu.PendingBurstHits)
	}

	for _, tc := range []struct {
		prof    int
		wantExt int
	}{
		{0, 1},
		{200, 2},
		{400, 3},
		{600, 4},
		{800, 5},
		{1200, 5},
	} {
		qbz := equipCatalogItemP6(t, gd, "QBZ95", "WG")
		qbz.Stack = 30
		setEquippedWeaponP6(wBu, aBu, qbz)
		aBu.AttackCD = 0
		aBu.PendingBurstHits = 0
		aBu.Proficiencies["WG"] = tc.prof
		wBu.SetInput(aBu.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
		wBu.Step(1)
		if aBu.PendingBurstHits != tc.wantExt {
			t.Fatalf("prof=%d: expected PendingBurstHits=%d (total %d hits), got %d", tc.prof, tc.wantExt, tc.wantExt+1, aBu.PendingBurstHits)
		}
	}

	// 3. WG: wg_shotgun fan + wg_cannon AOE
	wSG := NewSimWorld(gd)
	aSG := spawnDummyActorP6(wSG, "sg", 4, 20, 20, 5000)
	setEquippedWeaponP6(wSG, aSG, equipCatalogItemP6(t, gd, "☆散弹枪☆", "WG"))
	wSG.SetInput(aSG.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wSG.Step(1)
	snSG, _, _ := wSG.BuildSnapshotFor(1, aSG.ID)
	if len(snSG.Projectiles) < 5 {
		t.Fatalf("expected wg_shotgun to spawn >=5 pellets, got %d", len(snSG.Projectiles))
	}

	// 4. WC: wc_flat does NOT pierce; wc_lob applies 2:1 pull scaling and skips intermediate target
	wFlat := newOpenArenaWorldP6(t)
	aF := spawnDummyActorP6(wFlat, "wcFlat", 3, 20, 20, 5000)
	setEquippedWeaponP6(wFlat, aF, equipCatalogItemP6(t, gd, "☆仙女棒☆", "WC"))
	bFront := spawnDummyActorP6(wFlat, "front", 2, 23, 20, 5000)
	bBack := spawnDummyActorP6(wFlat, "back", 2, 26, 20, 5000)
	wFlat.SetInput(aF.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 8.0, ActionBit: protocol.ActionHoldAttack})
	wFlat.Step(1)
	wFlat.SetInput(aF.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 8.0, ActionBit: 0})
	for st := uint64(2); st <= 45; st++ {
		wFlat.Step(st)
	}
	if bFront.HP >= 5000 || bBack.HP != 5000 {
		t.Fatalf("expected wc_flat to hit front (%d<5000) and NOT pierce back (%d==5000)", bFront.HP, bBack.HP)
	}

	wLob := newOpenArenaWorldP6(t)
	aLob := spawnDummyActorP6(wLob, "wcLob", 3, 20, 20, 5000)
	setEquippedWeaponP6(wLob, aLob, equipCatalogItemP6(t, gd, "手榴弹", "WC"))
	// Explicit wall between (20,20) and (29,20) -> wc_lob arcs right OVER it!
	wLob.zones[aLob.MapID].Obstacles = append(wLob.zones[aLob.MapID].Obstacles, config.RectObstacle{ID: "wall1", X: 25.5, Y: 18, W: 1.0, H: 4.0})
	bMid := spawnDummyActorP6(wLob, "mid", 2, 24.5, 20, 5000)
	bLand := spawnDummyActorP6(wLob, "land", 2, 29.0, 20, 5000)
	wLob.SetInput(aLob.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 4.5, ActionBit: protocol.ActionHoldAttack})
	wLob.Step(1)
	wLob.SetInput(aLob.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 4.5, ActionBit: 0})
	for st := uint64(2); st <= 50; st++ {
		wLob.Step(st)
	}
	if bMid.HP != 5000 || bLand.HP >= 5000 {
		t.Fatalf("expected wc_lob 2:1 pull (4.5m->9m) to fly over mid (%d==5000) and blast land (%d<5000)", bMid.HP, bLand.HP)
	}

	// 4b. WC + 'r' burst follow-ups preserve release BurstAimYaw even if idle AimYaw flips after release
	wWcR := newOpenArenaWorldP6(t)
	aWcR := spawnDummyActorP6(wWcR, "wcBurst", 3, 20, 20, 5000)
	aWcR.Proficiencies["WC"] = 200 // >=1 follow-up
	wcBurstItem := &config.ItemSpec{TemplateID: "wep_wc_burst_test", OriginName: "连投飞刀", Name: "连投飞刀", Kind: "WC", Effect: 60, Stack: 20, Flags: []string{"r"}, WeaponClass: "wc_flat"}
	setEquippedWeaponP6(wWcR, aWcR, wcBurstItem)
	wWcR.SetInput(aWcR.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 6.0, ActionBit: protocol.ActionHoldAttack})
	wWcR.Step(1)
	wWcR.SetInput(aWcR.ID, protocol.InputFrame{AimYaw: 0, AimDistM: 6.0, ActionBit: 0})
	wWcR.Step(2)
	// Next tick idle mouse flips AimYaw to Math.PI (opposite direction) — follow-up must STILL fly east (VX > 0)
	wWcR.SetInput(aWcR.ID, protocol.InputFrame{AimYaw: math.Pi, AimDistM: 6.0, ActionBit: 0})
	seenProjs := make(map[uint64]float64)
	for st := uint64(3); st <= 10; st++ {
		wWcR.Step(st)
		sn, _, _ := wWcR.BuildSnapshotFor(st, aWcR.ID)
		for _, pr := range sn.Projectiles {
			if _, ok := seenProjs[pr.ID]; !ok {
				seenProjs[pr.ID] = pr.VX
			}
		}
	}
	if len(seenProjs) < 2 {
		t.Fatalf("expected WC + 'r' to spawn >=2 projectiles, got %d", len(seenProjs))
	}
	for pid, vx := range seenProjs {
		if vx <= 0 {
			t.Fatalf("expected WC burst projectile %d to fly east (BurstAimYaw=0), got VX=%.2f", pid, vx)
		}
	}

	// 5. WD: overlapping mines deal damage ONLY ONCE per wave; 'r' mines detonate multiple sequential waves
	wWD := newOpenArenaWorldP6(t)
	aD := spawnDummyActorP6(wWD, "bomber", 5, 20, 20, 5000)
	bVic := spawnDummyActorP6(wWD, "victim", 2, 21, 20, 30000)
	zD := wWD.zones[aD.MapID]
	zD.Mines[9001] = &Mine{ID: 9001, OwnerID: aD.ID, WeaponKey: "WD", DmgMult: 1.65, X: 20, Y: 20, RadiusM: 3.5, ElemEx: "u", BurstWaves: 1}
	wWD.DetonateMines(aD.ID)
	oneMineDmg := 30000 - bVic.HP

	bVic.HP = 30000
	zD.Mines[9002] = &Mine{ID: 9002, OwnerID: aD.ID, WeaponKey: "WD", DmgMult: 1.65, X: 20, Y: 20, RadiusM: 3.5, ElemEx: "u", BurstWaves: 1}
	zD.Mines[9003] = &Mine{ID: 9003, OwnerID: aD.ID, WeaponKey: "WD", DmgMult: 1.65, X: 20.2, Y: 20, RadiusM: 3.5, ElemEx: "u", BurstWaves: 1}
	zD.Mines[9004] = &Mine{ID: 9004, OwnerID: aD.ID, WeaponKey: "WD", DmgMult: 1.65, X: 19.8, Y: 20, RadiusM: 3.5, ElemEx: "u", BurstWaves: 1}
	wWD.DetonateMines(aD.ID)
	overlapDmg := 30000 - bVic.HP
	if overlapDmg <= 0 || overlapDmg > int(float64(oneMineDmg)*1.35) {
		t.Fatalf("expected 3 overlapping mines to hit ONCE per wave: one=%d overlap3=%d", oneMineDmg, overlapDmg)
	}

	// Burst 'r' mine (BurstWaves=2): fires Wave 0 now + Wave 1 over time
	bVic.HP = 30000
	zD.Mines[9005] = &Mine{ID: 9005, OwnerID: aD.ID, WeaponKey: "WD", DmgMult: 1.65, X: 20, Y: 20, RadiusM: 3.5, ElemEx: "e", BurstWaves: 2}
	wWD.DetonateMines(aD.ID)
	w0Dmg := 30000 - bVic.HP
	for st := uint64(1); st <= 15; st++ {
		wWD.Step(st)
	}
	totBurstDmg := 30000 - bVic.HP
	if totBurstDmg <= w0Dmg {
		t.Fatalf("expected 'r' WD mine to deal second wave damage over time: wave0=%d total=%d", w0Dmg, totBurstDmg)
	}

	// 6. WF: fan_spread (【信仰之山】, no 'r') spawns 4 visuals -> ONLY 1 damage hit total; Gungnir reaches ~20m
	wWF := newOpenArenaWorldP6(t)
	aF2 := spawnDummyActorP6(wWF, "reimu", 9, 20, 20, 5000)
	setEquippedWeaponP6(wWF, aF2, equipCatalogItemP6(t, gd, "【信仰之山】", "WF"))
	bWF := spawnDummyActorP6(wWF, "wfTarget", 2, 22.0, 20, 10000)
	wWF.SetInput(aF2.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wWF.Step(1)
	sCast, _, _ := wWF.BuildSnapshotFor(1, aF2.ID)
	if len(sCast.Projectiles) < 3 {
		t.Fatalf("expected 【信仰之山】 to spawn >=3 amulets, got %d", len(sCast.Projectiles))
	}
	hitsObserved := 0
	prevHP := bWF.HP
	if prevHP < 10000 {
		hitsObserved++
	}
	for st := uint64(2); st <= 18; st++ {
		wWF.SetInput(aF2.ID, protocol.InputFrame{})
		wWF.Step(st)
		if bWF.HP < prevHP {
			hitsObserved++
			prevHP = bWF.HP
		}
	}
	if bWF.HP == 10000 || hitsObserved != 1 {
		t.Fatalf("expected non-'r' multi-amulet WF cast to hit target ONCE, hits=%d HP=%d/10000", hitsObserved, bWF.HP)
	}

	// Spear The Gungnir reaches 18m
	for st := uint64(19); st <= 50; st++ {
		wWF.SetInput(aF2.ID, protocol.InputFrame{})
		wWF.Step(st)
	}
	setEquippedWeaponP6(wWF, aF2, equipCatalogItemP6(t, gd, "神枪『Spear The Gungnir』", "WF"))
	bFarG := spawnDummyActorP6(wWF, "gungnirTarget", 2, 38.0, 20, 10000)
	wWF.SetInput(aF2.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	wWF.Step(51)
	for st := uint64(52); st <= 60; st++ {
		wWF.SetInput(aF2.ID, protocol.InputFrame{})
		wWF.Step(st)
	}
	if bFarG.HP >= 10000 {
		t.Fatalf("expected 神枪『Spear The Gungnir』 (20m range) to hit target at 18m, HP=%d/10000", bFarG.HP)
	}
}

func TestPhase6GunSpreadBurstFocusAndFireSlow(t *testing.T) {
	gd := loadCombatTestData(t)
	w := newOpenArenaWorldP6(t)

	// 1. Novice WG spread (~15 deg standing, ~20 deg moving) tightening with prof & c4_stable
	a := spawnDummyActorP6(w, "gunner", 2, 20, 20, 5000)
	a.Proficiencies["WG"] = 0
	setEquippedWeaponP6(w, a, equipCatalogItemP6(t, gd, "QBZ95 Burst Fire", "WG"))

	w.mu.Lock()
	a.StationarySec = 0
	spreadMoving, maxMoving := w.computeGunSpreadDegLocked(a, "WG", w.weaponProfileForActor(a), "")
	a.StationarySec = 1.0
	spreadStand, _ := w.computeGunSpreadDegLocked(a, "WG", w.weaponProfileForActor(a), "")
	w.mu.Unlock()
	if math.Abs(spreadMoving-20.0) > 0.01 || math.Abs(maxMoving-20.0) > 0.01 {
		t.Fatalf("expected novice moving WG spread ~20 deg, got %.3f (max %.3f)", spreadMoving, maxMoving)
	}
	if math.Abs(spreadStand-15.0) > 0.01 {
		t.Fatalf("expected novice standing WG spread 15 deg, got %.3f", spreadStand)
	}

	// Proficiency + Club 4 c4_stable reduce spread; c4_aiming zeros it
	sniper := spawnDummyActorP6(w, "c4", 4, 25, 25, 5000)
	sniper.Proficiencies["WG"] = 250
	sniper.SkillLevels["c4_stable"] = 6
	sniper.StationarySec = 1.0
	setEquippedWeaponP6(w, sniper, equipCatalogItemP6(t, gd, "QBZ95 Burst Fire", "WG"))
	w.mu.Lock()
	spreadSkill, _ := w.computeGunSpreadDegLocked(sniper, "WG", w.weaponProfileForActor(sniper), "")
	spreadAiming, _ := w.computeGunSpreadDegLocked(sniper, "WG", w.weaponProfileForActor(sniper), "c4_aiming")
	w.mu.Unlock()
	if spreadSkill >= spreadStand*0.4 || spreadSkill <= 0 {
		t.Fatalf("expected prof=250 + c4_stable=6 to tighten spread sharply (<%.2f), got %.3f", spreadStand*0.4, spreadSkill)
	}
	if spreadAiming != 0 {
		t.Fatalf("expected c4_aiming spread 0, got %.3f", spreadAiming)
	}

	// 2. Burst weapon (QBZ95 with 'r') independently re-rolls scatter angle per burst shot
	bShooter := spawnDummyActorP6(w, "burst", 2, 40, 40, 5000)
	bShooter.Proficiencies["WG"] = 0
	qbz := equipCatalogItemP6(t, gd, "QBZ95", "WG")
	qbz.Stack = 30
	setEquippedWeaponP6(w, bShooter, qbz)
	z := w.zones[bShooter.MapID]
	yawsSeen := make(map[int64]bool)
	w.SetInput(bShooter.ID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(1)
	w.mu.Lock()
	for _, pr := range z.Projectiles {
		if pr.OwnerID == bShooter.ID {
			yaw := math.Atan2(pr.VY, pr.VX)
			yawsSeen[int64(math.Round(yaw*1e6))] = true
		}
	}
	w.mu.Unlock()
	for st := uint64(2); st <= 18; st++ {
		w.SetInput(bShooter.ID, protocol.InputFrame{})
		w.Step(st)
		w.mu.Lock()
		for _, pr := range z.Projectiles {
			if pr.OwnerID == bShooter.ID {
				yaw := math.Atan2(pr.VY, pr.VX)
				yawsSeen[int64(math.Round(yaw*1e6))] = true
			}
		}
		w.mu.Unlock()
	}
	if len(yawsSeen) < 2 {
		t.Fatalf("expected wg_burst segments to re-roll distinct scatter angles, got %d unique yaws", len(yawsSeen))
	}

	// 3. Heavy gun (WJ) severe moving spread -> smooth convergence to 0 over 1.0s standing still
	var wjItem *config.ItemSpec
	for _, tmpl := range gd.Templates {
		if tmpl.Kind == "WJ" {
			inst := tmpl.NewInstance()
			inst.Stack = 10
			wjItem = &inst
			break
		}
	}
	if wjItem == nil {
		t.Fatalf("expected at least one WJ heavy gun template")
	}
	wH := newOpenArenaWorldP6(t)
	heavy := spawnDummyActorP6(wH, "heavy", 2, 30, 30, 5000)
	heavy.Proficiencies["WG"] = 0
	setEquippedWeaponP6(wH, heavy, wjItem)

	// Walk right for a few ticks so StationarySec == 0
	tick := uint64(1)
	for i := 0; i < 6; i++ {
		wH.SetInput(heavy.ID, protocol.InputFrame{MoveX: 1, MoveY: 0, AimYaw: 0})
		wH.Step(tick)
		tick++
	}
	snapMove, _, _ := wH.BuildSnapshotFor(1, heavy.ID)
	if snapMove.Self.GunSpreadDeg < 20.0 || snapMove.Self.GunMaxSpreadDeg < 20.0 {
		t.Fatalf("expected WJ moving spread >= 20 deg, got cur=%.2f max=%.2f", snapMove.Self.GunSpreadDeg, snapMove.Self.GunMaxSpreadDeg)
	}
	if math.Abs(snapMove.Self.GunSpreadDeg-snapMove.Self.GunMaxSpreadDeg) > 0.05 {
		t.Fatalf("expected moving WJ spread at outer max ring (%.2f == %.2f)", snapMove.Self.GunSpreadDeg, snapMove.Self.GunMaxSpreadDeg)
	}

	// Stand still ~0.50s (15 ticks) -> partial convergence
	for i := 0; i < 15; i++ {
		wH.SetInput(heavy.ID, protocol.InputFrame{AimYaw: 0})
		wH.Step(tick)
		tick++
	}
	snapHalf, _, _ := wH.BuildSnapshotFor(1, heavy.ID)
	if snapHalf.Self.GunSpreadDeg <= 1.0 || snapHalf.Self.GunSpreadDeg >= snapMove.Self.GunMaxSpreadDeg-1.0 {
		t.Fatalf("expected WJ half-second focus mid-way convergence, got %.2f (max %.2f)", snapHalf.Self.GunSpreadDeg, snapMove.Self.GunMaxSpreadDeg)
	}

	// Stand still past 1.0s total (18 more ticks) -> full pinpoint convergence (0 deg)
	for i := 0; i < 18; i++ {
		wH.SetInput(heavy.ID, protocol.InputFrame{AimYaw: 0})
		wH.Step(tick)
		tick++
	}
	snapFocused, _, _ := wH.BuildSnapshotFor(1, heavy.ID)
	if snapFocused.Self.GunSpreadDeg != 0 {
		t.Fatalf("expected WJ spread to reach 0 after >=1.0s standing still, got %.3f", snapFocused.Self.GunSpreadDeg)
	}

	// 4. Firing move-speed penalty (-30% instant -> linear recovery over 0.50s)
	wS := newOpenArenaWorldP6(t)
	runner := spawnDummyActorP6(wS, "runner", 2, 20, 20, 5000)
	semi := equipCatalogItemP6(t, gd, "QBZ95 Burst Fire", "WG")
	semi.Stack = 20
	setEquippedWeaponP6(wS, runner, semi)

	wS.SetInput(runner.ID, protocol.InputFrame{MoveX: 1, AimYaw: 0})
	wS.Step(1)
	baseSpd := runner.CurrentSpeed
	if baseSpd <= 2.5 {
		t.Fatalf("expected normal WG move speed > 2.5 m/s, got %.3f", baseSpd)
	}

	// Shoot while moving
	wS.SetInput(runner.ID, protocol.InputFrame{MoveX: 1, AimYaw: 0, ActionBit: protocol.ActionAttack})
	wS.Step(2)
	slowRatio := runner.CurrentSpeed / baseSpd
	if slowRatio < 0.66 || slowRatio > 0.78 {
		t.Fatalf("expected ~0.70x move speed immediately after firing, got %.3fx (cur=%.3f base=%.3f)", slowRatio, runner.CurrentSpeed, baseSpd)
	}

	// Step ~0.25s (7 ticks): should be recovering around ~0.85x
	for st := uint64(3); st <= 9; st++ {
		wS.SetInput(runner.ID, protocol.InputFrame{MoveX: 1, AimYaw: 0})
		wS.Step(st)
	}
	midRatio := runner.CurrentSpeed / baseSpd
	if midRatio <= slowRatio+0.05 || midRatio >= 0.99 {
		t.Fatalf("expected partial linear recovery mid-0.5s window (~0.85x), got %.3fx", midRatio)
	}

	// Step past 0.50s (10 more ticks): back to full 1.00x speed
	for st := uint64(10); st <= 20; st++ {
		wS.SetInput(runner.ID, protocol.InputFrame{MoveX: 1, AimYaw: 0})
		wS.Step(st)
	}
	recRatio := runner.CurrentSpeed / baseSpd
	if math.Abs(recRatio-1.0) > 0.02 || runner.FireSlowLeft != 0 {
		t.Fatalf("expected full speed recovery after 0.50s, got %.3fx (FireSlowLeft=%.3f)", recRatio, runner.FireSlowLeft)
	}
}
