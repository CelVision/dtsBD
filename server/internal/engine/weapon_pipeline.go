package engine

import (
	"math"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

type detonateMineEntry struct {
	X, Y         float64
	Rad          float64
	DmgMult      float64
	StealthBonus float64
	WeaponKey    string
	SrcLabel     string
	ArmedTag     string
	ElemEx       string
	HighEx       bool
	Waves        int
}

// PendingBlastWave schedules a deferred WD detonation wave across participating mines
// while deduplicating hits per target across all mines in the same wave.
type PendingBlastWave struct {
	Delay   float64
	OwnerID uint64
	Entries []detonateMineEntry
	HitIDs  map[uint64]bool
}

// PendingBarrageShot schedules delayed WF spellcard sub-emissions (laser delays, staggered waves).
type PendingBarrageShot struct {
	Delay      float64
	OwnerID    uint64
	Kind       string // "beam" | "proj" | "blast"
	X, Y       float64
	Yaw        float64
	RangeM     float64
	WidthM     float64
	SpeedMps   float64
	RadiusM    float64
	DmgMult    float64
	TrueDmg    int
	WfSpFactor float64
	ArmedSkill string
	Shape      string
	SubPattern string
	SpeedCurve string
	Color      string
	Colors     []string
	SourceLbl  string
	SharedHit  map[uint64]bool
	AllowBurst bool
}

func weaponClassForItem(it *config.ItemSpec) string {
	if it == nil || !strings.HasPrefix(it.Kind, "W") {
		return ""
	}
	if it.WeaponClass != "" {
		return it.WeaponClass
	}
	return config.DefaultWeaponClass(it.Kind)
}

// WeaponKeyLabel returns the player-facing Chinese weapon category name without exposing internal codes.
func WeaponKeyLabel(key string) string {
	k := strings.ToUpper(strings.TrimSpace(key))
	switch {
	case strings.HasPrefix(k, "WK"):
		return "斩系（锐器）"
	case strings.HasPrefix(k, "WP"):
		return "殴系（钝器）"
	case k == "WN":
		return "空手"
	case strings.HasPrefix(k, "WJ"):
		return "重型射系"
	case strings.HasPrefix(k, "WG"):
		return "射系"
	case strings.HasPrefix(k, "WC"):
		return "投系"
	case strings.HasPrefix(k, "WD"):
		return "爆系"
	case strings.HasPrefix(k, "WF"):
		return "灵系"
	case strings.HasPrefix(k, "WB"):
		return "弓系"
	default:
		return "兵器"
	}
}

func equipSlotLabel(slot string) string {
	switch slot {
	case "weapon":
		return "武器"
	case "body":
		return "身体防具"
	case "head":
		return "头部防具"
	case "arm":
		return "手臂防具"
	case "foot":
		return "足部防具"
	case "accessory":
		return "饰品"
	default:
		return "装备"
	}
}

func (w *SimWorld) weaponClassForActor(a *Actor) string {
	if a == nil || a.Equipment == nil {
		return "wn_unarmed"
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "" {
		return "wn_unarmed"
	}
	if wep.WeaponClass != "" {
		return wep.WeaponClass
	}
	return config.DefaultWeaponClass(wep.Kind)
}

func (w *SimWorld) weaponProfileForActor(a *Actor) config.WeaponActionSpec {
	wepKey := w.equippedWeaponKey(a)
	wc := w.weaponClassForActor(a)
	if w.gd != nil && w.gd.Weapons.Profiles != nil {
		if p, ok := w.gd.Weapons.Profiles[wc]; ok {
			if p.WeaponClass == "" {
				p.WeaponClass = wc
			}
			return p
		}
		if p, ok := w.gd.Weapons.Profiles[wepKey]; ok {
			if p.WeaponClass == "" {
				p.WeaponClass = wc
			}
			return p
		}
		if p, ok := w.gd.Weapons.Profiles["WN"]; ok {
			return p
		}
	}
	return config.WeaponActionSpec{Kind: wepKey, WeaponClass: wc, RangeM: 1.5, ArcDeg: 100}
}

func isStaticSlashKind(kind string) bool {
	return strings.HasPrefix(kind, "explosion") ||
		kind == "mini_explosion" ||
		kind == "WC_land" ||
		kind == "WF_wave" ||
		strings.HasPrefix(kind, "wf_") ||
		strings.HasPrefix(kind, "beam")
}

var elemColorPriority = []struct {
	flag  string
	color string
}{
	{"u", "#fb923c"},
	{"f", "#ef4444"},
	{"i", "#38bdf8"},
	{"k", "#7dd3fc"},
	{"e", "#a855f7"},
	{"p", "#4ade80"},
	{"w", "#facc15"},
	{"d", "#f97316"},
}

func primaryElemForItem(it *config.ItemSpec, extraEx string) string {
	for _, entry := range elemColorPriority {
		if extraEx == entry.flag {
			return entry.flag
		}
	}
	if it == nil {
		return "d"
	}
	for _, entry := range elemColorPriority {
		if hasFlagToken(it.Flags, entry.flag) {
			return entry.flag
		}
	}
	return ""
}

func elemColorHex(ex string) string {
	for _, entry := range elemColorPriority {
		if entry.flag == ex {
			return entry.color
		}
	}
	return "#f97316"
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// executeBlastWaveLocked resolves one wave of WD explosions, enforcing 1 hit per target per wave
// even when multiple deployed mines overlap the same coordinates.
func (w *SimWorld) executeBlastWaveLocked(z *MapZone, owner *Actor, ownerID uint64, entries []detonateMineEntry, hitIDs map[uint64]bool, ttlBoost float64) int {
	if z == nil || len(entries) == 0 {
		return 0
	}
	if hitIDs == nil {
		hitIDs = make(map[uint64]bool)
	}
	hits := 0
	for _, dm := range entries {
		col := elemColorHex(dm.ElemEx)
		if dm.ElemEx == "" {
			col = "#f97316"
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID:      w.allocID(),
			OwnerID: ownerID,
			Kind:    "explosion",
			SubKind: "wd_ring",
			Elem:    dm.ElemEx,
			Color:   col,
			X:       dm.X,
			Y:       dm.Y,
			RadiusM: dm.Rad,
			ArcDeg:  360,
			TTL:     0.35 + ttlBoost,
		})
		z.SoundPings = append(z.SoundPings, SoundPing{
			ID: w.allocID(), Kind: "explosion", X: dm.X, Y: dm.Y, TTL: 2.2,
		})
		for _, cid := range z.Grid.QueryRadius(dm.X, dm.Y, dm.Rad+ActorRadius) {
			if cid == ownerID || hitIDs[cid] {
				continue
			}
			target := w.actors[cid]
			if target == nil || !target.Alive || target.MapID != z.Meta.ID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(owner, target) {
				continue
			}
			tr := target.RadiusM
			if tr <= 0 {
				tr = ActorRadius
			}
			if TorusDistSq(dm.X, dm.Y, target.X, target.Y, MapSize) <= (dm.Rad+tr)*(dm.Rad+tr) && !segmentBlockedByBlastWall(z, dm.X, dm.Y, target.X, target.Y) {
				hitIDs[cid] = true
				hits++
				w.ResolveCombatHit(owner, target, CombatOpts{
					WeaponKey:         dm.WeaponKey,
					DmgMult:           dm.DmgMult,
					SourceLabel:       dm.SrcLabel,
					ArmedSkill:        dm.ArmedTag,
					StealthBlastBonus: dm.StealthBonus,
					HighExplosive:     dm.HighEx,
					SkipMiniBlastVFX:  true,
				})
			}
		}
	}
	return hits
}

func (w *SimWorld) stepPendingBlastsLocked(z *MapZone) {
	if z == nil || len(z.PendingBlasts) == 0 {
		return
	}
	keep := z.PendingBlasts[:0]
	for i := range z.PendingBlasts {
		pw := &z.PendingBlasts[i]
		pw.Delay -= Dt
		if pw.Delay <= 0 {
			owner := w.actors[pw.OwnerID]
			w.executeBlastWaveLocked(z, owner, pw.OwnerID, pw.Entries, pw.HitIDs, 0.10)
			continue
		}
		keep = append(keep, *pw)
	}
	z.PendingBlasts = keep
}

func (w *SimWorld) stepPendingBarragesLocked(z *MapZone) {
	if z == nil || len(z.PendingBarrageShots) == 0 {
		return
	}
	keep := z.PendingBarrageShots[:0]
	for i := range z.PendingBarrageShots {
		ps := &z.PendingBarrageShots[i]
		ps.Delay -= Dt
		if ps.Delay <= 0 {
			owner := w.actors[ps.OwnerID]
			if owner == nil || !owner.Alive || owner.MapID != z.Meta.ID {
				continue
			}
			switch ps.Kind {
			case "beam":
				w.fireBeamStrikeLocked(z, owner, ps.X, ps.Y, ps.Yaw, ps.RangeM, ps.WidthM, ps.Shape, ps.Color, ps.Colors, CombatOpts{
					WeaponKey:   "WF",
					DmgMult:     ps.DmgMult,
					TrueDmg:     ps.TrueDmg,
					WfSpFactor:  ps.WfSpFactor,
					SourceLabel: ps.SourceLbl,
					ArmedSkill:  ps.ArmedSkill,
				}, ps.SharedHit)
			case "blast":
				w.detonateBarragePointLocked(z, owner, ps.X, ps.Y, ps.RadiusM, ps.Color, CombatOpts{
					WeaponKey:   "WF",
					DmgMult:     ps.DmgMult,
					TrueDmg:     ps.TrueDmg,
					WfSpFactor:  ps.WfSpFactor,
					SourceLabel: ps.SourceLbl,
					ArmedSkill:  ps.ArmedSkill,
				}, ps.SharedHit)
			case "proj":
				w.spawnStyledProjectileLocked(z, owner, "wf_orb", ps.X, ps.Y, ps.Yaw, ps.SpeedMps, ps.RangeM, ps.RadiusM, "WF", ps.DmgMult, ps.TrueDmg, ps.WfSpFactor, ps.ArmedSkill, ps.Shape, ps.SubPattern, ps.SpeedCurve, ps.Color, ps.Colors, true, 0, ps.SharedHit)
			}
			continue
		}
		keep = append(keep, *ps)
	}
	z.PendingBarrageShots = keep
}

// dashStepActorLocked advances an actor along yaw up to distM while respecting obstacle geometry.
func (w *SimWorld) dashStepActorLocked(z *MapZone, a *Actor, yaw, distM float64) {
	if z == nil || a == nil || distM <= 0 {
		return
	}
	steps := int(math.Ceil(distM / 0.25))
	if steps < 1 {
		steps = 1
	}
	stepD := distM / float64(steps)
	cosY, sinY := math.Cos(yaw), math.Sin(yaw)
	for i := 0; i < steps; i++ {
		nx := WrapCoord(a.X+cosY*stepD, MapSize)
		ny := WrapDelta(a.Y+sinY*stepD, MapSize)
		_ = ny
		ny = WrapCoord(a.Y+sinY*stepD, MapSize)
		if circleHitsAnyObstacle(z, nx, ny, ActorRadius) {
			break
		}
		a.X, a.Y = nx, ny
	}
}

// performMeleeGeometryLocked unifies sector, rect, and outer-ring (whip deadzone) melee sweeps.
func (w *SimWorld) performMeleeGeometryLocked(z *MapZone, att *Actor, shape, slashKind, subKind, color string, minRangeM, rangeM, widthM, arcDeg float64, opts CombatOpts, stunSec float64) {
	if shape == "" {
		shape = "sector"
	}
	ttl := 0.22
	if subKind == "wp_heavy_club" || slashKind == "gunbutt" {
		ttl = 0.26
	}
	z.Slashes = append(z.Slashes, SlashFX{
		ID:         w.allocID(),
		OwnerID:    att.ID,
		Kind:       slashKind,
		SubKind:    subKind,
		ComboStep:  att.ComboStep,
		Color:      color,
		X:          att.X,
		Y:          att.Y,
		Yaw:        att.AimYaw,
		MinRadiusM: minRangeM,
		RadiusM:    rangeM,
		WidthM:     widthM,
		ArcDeg:     arcDeg,
		TTL:        ttl,
	})
	dashBackM := opts.DistM
	opts.DistM = 0
	sweep := ActiveMeleeSweep{
		ID:        w.allocID(),
		Kind:      slashKind,
		Shape:     shape,
		Yaw:       att.AimYaw,
		MinRangeM: minRangeM,
		RangeM:    rangeM,
		WidthM:    widthM,
		ArcDeg:    arcDeg,
		DashBackM: dashBackM,
		Opts:      opts,
		StunSec:   stunSec,
		TTL:       0.12,
		HitIDs:    make(map[uint64]bool),
	}
	w.evalMeleeSweepTickLocked(z, att, &sweep, true)
	att.ActiveSwings = append(att.ActiveSwings, sweep)
}

func (w *SimWorld) sweepHitsTarget(att *Actor, sw *ActiveMeleeSweep, tx, ty, tr float64) bool {
	dx := WrapDelta(tx-att.X, MapSize)
	dy := WrapDelta(ty-att.Y, MapSize)
	if sw.Shape == "rect" {
		fx, fy := math.Cos(sw.Yaw), math.Sin(sw.Yaw)
		rx, ry := -fy, fx
		halfW := sw.WidthM * 0.5
		if halfW <= 0 {
			halfW = 0.5
		}
		fwd := dx*fx + dy*fy
		side := math.Abs(dx*rx + dy*ry)
		return fwd >= -0.25 && fwd <= sw.RangeM+tr && side <= halfW+tr
	}
	if sw.DashBackM > 0 {
		fx, fy := math.Cos(sw.Yaw), math.Sin(sw.Yaw)
		rx, ry := -fy, fx
		fwd := dx*fx + dy*fy
		side := math.Abs(dx*rx + dy*ry)
		if fwd >= -sw.DashBackM-tr && fwd <= sw.RangeM+tr && side <= 0.85+tr {
			return true
		}
	}
	distSq := dx*dx + dy*dy
	if distSq > (sw.RangeM+tr)*(sw.RangeM+tr) {
		return false
	}
	if sw.MinRangeM > 0 && distSq < sw.MinRangeM*sw.MinRangeM {
		return false
	}
	halfRad := (sw.ArcDeg * 0.5) * (math.Pi / 180.0)
	ang := math.Atan2(dy, dx)
	return math.Abs(normalizeAngle(ang-sw.Yaw)) <= halfRad
}

func (w *SimWorld) triggerWPChargeAttackLocked(z *MapZone, a *Actor, prof config.WeaponActionSpec, chargeRatio float64, fromTap bool) {
	chargeRatio = clampFloat(chargeRatio, 0, 1)
	if fromTap {
		chargeRatio = 0
	}
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	hitRatio := w.ComputeHitRatio(a, wepKey)
	fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
	armedSkill := w.consumeArmedSkillLocked(a)

	cycleSec := (prof.WindupSec + prof.RecoverySec) / hitRatio
	a.AttackCD = cycleSec
	a.FireSlowLeft = 0.50

	minDmg := prof.MinDmgMult
	if minDmg <= 0 {
		minDmg = 0.10
	}
	maxDmg := prof.MaxDmgMult
	if maxDmg <= 0 {
		maxDmg = 1.0
	}
	dmgMult := minDmg + (maxDmg-minDmg)*chargeRatio

	if prof.WeaponClass == "wp_brick" {
		if chargeRatio >= 0.999 {
			dmgMult = maxDmg
			chaseDur := prof.ChaseBuffSec
			if chaseDur <= 0 {
				chaseDur = 2.0
			}
			a.BrickChaseLeft = chaseDur
		} else if a.BrickChaseLeft > 0 {
			a.BrickChaseLeft = 0
			chaseMult := prof.ChaseBuffMult
			if chaseMult <= 0 {
				chaseMult = 1.0
			}
			dmgMult = chaseMult
		}
	}

	dmgMult *= fatigueMult
	srcLabel := prof.Name
	if srcLabel == "" {
		srcLabel = "重击"
	}
	if armedSkill == "c1_stalk" {
		dmgMult *= 1.4
		srcLabel = "奇袭重击"
	} else if a.ComboStep == 1 {
		dmgMult *= 1.25
	}
	a.ComboStep = (a.ComboStep + 1) % 2
	a.ComboResetT = 0.6

	minRangeR := prof.MinRangeRatio
	if minRangeR <= 0 {
		minRangeR = 1.0
	}
	rangeScale := minRangeR + (1.0-minRangeR)*chargeRatio
	rngM := prof.RangeM * rangeScale * (0.85 + 0.15*hitRatio)

	shape := "sector"
	minRngM := 0.0
	widthM := prof.WidthM
	arcDeg := prof.ArcDeg
	if arcDeg <= 0 {
		arcDeg = 105
	}

	var dashedM float64
	switch prof.WeaponClass {
	case "wp_heavy_club":
		shape = "rect"
		minW := prof.MinWidthRatio
		if minW <= 0 {
			minW = 0.30
		}
		widthM = prof.WidthM * (minW + (1.0-minW)*chargeRatio)
		if widthM < 0.45 {
			widthM = 0.45
		}
	case "wp_gauntlet":
		if chargeRatio >= 0.20 {
			dashD := prof.DashDistM * chargeRatio
			if dashD <= 0 {
				dashD = 1.5 * chargeRatio
			}
			oldX, oldY := a.X, a.Y
			w.dashStepActorLocked(z, a, a.AimYaw, dashD)
			dashedM = math.Sqrt(TorusDistSq(oldX, oldY, a.X, a.Y, MapSize))
		} else {
			dmgMult = minDmg * fatigueMult
		}
	case "wp_whip":
		shape = "whip"
		if chargeRatio >= 0.999 {
			dz := prof.DeadzoneRatio
			if dz <= 0 {
				dz = 0.30
			}
			rngM = prof.RangeM * (0.85 + 0.15*hitRatio)
			minRngM = rngM * dz
		} else {
			rngM = prof.RangeM * minRangeR * (0.85 + 0.15*hitRatio)
			minRngM = 0
		}
	}

	opts := CombatOpts{
		WeaponKey:      wepKey,
		DmgMult:        dmgMult,
		DistM:          dashedM,
		SourceLabel:    srcLabel,
		AllowMeleeWear: true,
		ArmedSkill:     armedSkill,
	}
	w.performMeleeGeometryLocked(z, a, shape, wepKey, prof.WeaponClass, "", minRngM, rngM, widthM, arcDeg, opts, 0)
	w.maybeQueueMultiHitLocked(a, wepKey)
}

func (w *SimWorld) raycastObstacleDistLocked(z *MapZone, ox, oy, yaw, maxDist float64) float64 {
	if z == nil || maxDist <= 0 {
		return maxDist
	}
	dx, dy := math.Cos(yaw), math.Sin(yaw)
	step := 0.25
	for d := step; d <= maxDist; d += step {
		px := WrapCoord(ox+dx*d, MapSize)
		py := WrapCoord(oy+dy*d, MapSize)
		if pointInsideObstacle(z, px, py) {
			return math.Max(0.2, d-step*0.5)
		}
	}
	return maxDist
}

func (w *SimWorld) fireBeamStrikeLocked(z *MapZone, att *Actor, ox, oy, yaw, rangeM, widthM float64, subKind, color string, colors []string, opts CombatOpts, sharedHit map[uint64]bool) {
	if z == nil || att == nil {
		return
	}
	hitLen := w.raycastObstacleDistLocked(z, ox, oy, yaw, rangeM)
	if color == "" {
		color = "#38bdf8"
	}
	z.Slashes = append(z.Slashes, SlashFX{
		ID:      w.allocID(),
		OwnerID: att.ID,
		Kind:    "beam",
		SubKind: subKind,
		Color:   color,
		Colors:  append([]string(nil), colors...),
		X:       ox,
		Y:       oy,
		Yaw:     yaw,
		RadiusM: hitLen,
		WidthM:  widthM,
		ArcDeg:  0,
		TTL:     0.22,
	})
	if opts.WeaponKey == "WG" || opts.WeaponKey == "WJ" {
		z.SoundPings = append(z.SoundPings, SoundPing{
			ID: w.allocID(), Kind: "laser", X: ox, Y: oy, TTL: 1.8,
		})
	}
	fx, fy := math.Cos(yaw), math.Sin(yaw)
	rx, ry := -fy, fx
	halfW := widthM * 0.5
	if halfW < 0.28 {
		halfW = 0.28
	}
	candIDs := z.Grid.QueryRadius(ox, oy, hitLen+widthM+1.0)
	for _, cid := range candIDs {
		if cid == att.ID {
			continue
		}
		if sharedHit != nil && sharedHit[cid] {
			continue
		}
		target := w.actors[cid]
		if target == nil || !target.Alive || target.MapID != z.Meta.ID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(att, target) {
			continue
		}
		tr := target.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		dx := WrapDelta(target.X-ox, MapSize)
		dy := WrapDelta(target.Y-oy, MapSize)
		fwd := dx*fx + dy*fy
		side := math.Abs(dx*rx + dy*ry)
		if fwd >= -0.2 && fwd <= hitLen+tr && side <= halfW+tr && !segmentBlockedByBlastWall(z, ox, oy, target.X, target.Y) {
			if sharedHit != nil {
				sharedHit[cid] = true
			}
			w.ResolveCombatHit(att, target, opts)
		}
	}
}

func (w *SimWorld) detonateBarragePointLocked(z *MapZone, att *Actor, px, py, blastR float64, color string, opts CombatOpts, sharedHit map[uint64]bool) {
	if z == nil || att == nil {
		return
	}
	if blastR <= 0 {
		blastR = 1.8
	}
	if color == "" {
		color = "#f97316"
	}
	z.Slashes = append(z.Slashes, SlashFX{
		ID:      w.allocID(),
		OwnerID: att.ID,
		Kind:    "explosion",
		SubKind: "wf_blast",
		Color:   color,
		X:       px,
		Y:       py,
		RadiusM: blastR,
		ArcDeg:  360,
		TTL:     0.32,
	})
	z.SoundPings = append(z.SoundPings, SoundPing{
		ID: w.allocID(), Kind: "explosion", X: px, Y: py, TTL: 1.6,
	})
	for _, cid := range z.Grid.QueryRadius(px, py, blastR+ActorRadius) {
		if cid == att.ID {
			continue
		}
		if sharedHit != nil && sharedHit[cid] {
			continue
		}
		target := w.actors[cid]
		if target == nil || !target.Alive || target.MapID != z.Meta.ID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(att, target) {
			continue
		}
		tr := target.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		if TorusDistSq(px, py, target.X, target.Y, MapSize) <= (blastR+tr)*(blastR+tr) && !segmentBlockedByBlastWall(z, px, py, target.X, target.Y) {
			if sharedHit != nil {
				sharedHit[cid] = true
			}
			w.ResolveCombatHit(att, target, opts)
		}
	}
}

func (w *SimWorld) spawnStyledProjectileLocked(z *MapZone, att *Actor, kind string, ox, oy, yaw, speed, rangeM, radiusM float64, wepKey string, dmgMult float64, trueDmg int, wfSpFactor float64, armedSkill, shape, subPattern, speedCurve, color string, colors []string, noPierce bool, endBlastR float64, sharedHit map[uint64]bool) *Projectile {
	if z == nil || att == nil {
		return nil
	}
	if speed <= 0 {
		speed = 8.5
	}
	if rangeM <= 0 {
		rangeM = 5.5
	}
	pid := w.allocID()
	vx := math.Cos(yaw) * speed
	vy := math.Sin(yaw) * speed
	dmg := w.effectiveAtt(att) + int(math.Round(float64(w.effectiveAtt(att))*dmgMult*0.25))
	p := &Projectile{
		ID:              pid,
		OwnerID:         att.ID,
		Kind:            kind,
		WeaponKey:       wepKey,
		DmgMult:         dmgMult,
		WfSpFactor:      wfSpFactor,
		SubPattern:      subPattern,
		Shape:           shape,
		Color:           color,
		Colors:          append([]string(nil), colors...),
		RadiusM:         radiusM,
		SpeedCurve:      speedCurve,
		OrigSpeedMps:    speed,
		MaxRangeM:       rangeM,
		BaseYaw:         yaw,
		NoPierce:        noPierce,
		EndBlastRadiusM: endBlastR,
		SharedHitIDs:    sharedHit,
		X:               ox,
		Y:               oy,
		VX:              vx,
		VY:              vy,
		Damage:          dmg,
		TrueDamage:      trueDmg,
		DistLeft:        rangeM,
		ArmedSkill:      armedSkill,
		HitIDs:          make(map[uint64]bool),
	}
	z.Projectiles[pid] = p
	return p
}

func (w *SimWorld) stepProjectileMotionLocked(z *MapZone, p *Projectile) {
	if p == nil || p.SpeedCurve == "" {
		return
	}
	p.AgeSec += Dt
	switch p.SpeedCurve {
	case "fast_then_decel":
		progress := 0.0
		if p.MaxRangeM > 0 {
			progress = p.TraveledM / p.MaxRangeM
		}
		scale := 1.0
		if progress > 0.5 {
			frac := clampFloat((progress-0.5)/0.5, 0, 1)
			scale = math.Max(0.20, 1.0-0.80*frac)
		}
		spd := p.OrigSpeedMps * scale
		ang := math.Atan2(p.VY, p.VX)
		p.VX = math.Cos(ang) * spd
		p.VY = math.Sin(ang) * spd
	case "pause_dash":
		var spd float64
		switch {
		case p.AgeSec < 0.14:
			spd = p.OrigSpeedMps * 0.28
		case p.AgeSec < 0.26:
			spd = 0.05
		default:
			spd = p.OrigSpeedMps * 1.45
		}
		p.VX = math.Cos(p.BaseYaw) * spd
		p.VY = math.Sin(p.BaseYaw) * spd
	case "zigzag_width":
		latSpeed := math.Cos(p.AgeSec*22.0) * 7.5
		fx, fy := math.Cos(p.BaseYaw), math.Sin(p.BaseYaw)
		rx, ry := -fy, fx
		p.VX = fx*p.OrigSpeedMps + rx*latSpeed
		p.VY = fy*p.OrigSpeedMps + ry*latSpeed
	case "helix":
		latSpeed := math.Cos(p.AgeSec*16.0+p.CurvePhase) * 3.4
		fx, fy := math.Cos(p.BaseYaw), math.Sin(p.BaseYaw)
		rx, ry := -fy, fx
		p.VX = fx*p.OrigSpeedMps + rx*latSpeed
		p.VY = fy*p.OrigSpeedMps + ry*latSpeed
	case "side_converge":
		if p.AgeSec >= 0.14 && p.CurvePhase == 0 {
			p.CurvePhase = 1
			dx := WrapDelta(p.TargetX-p.X, MapSize)
			dy := WrapDelta(p.TargetY-p.Y, MapSize)
			if dx != 0 || dy != 0 {
				ang := math.Atan2(dy, dx)
				p.VX = math.Cos(ang) * p.OrigSpeedMps
				p.VY = math.Sin(ang) * p.OrigSpeedMps
			}
		}
	}
}

func (w *SimWorld) deliverGunSubclassLocked(z *MapZone, a *Actor, prof config.WeaponActionSpec, wepKey string, dmgMult, rangeM float64, armedSkill string, isFollowup bool) {
	wep := a.Equipment["weapon"]
	elem := primaryElemForItem(wep, "")
	color := elemColorHex(elem)
	if color == "" && prof.WeaponClass == "wg_laser" {
		color = "#38bdf8"
	}
	srcLabel := prof.Name
	if srcLabel == "" {
		srcLabel = "射击"
	}
	if armedSkill == "c4_sniper" {
		srcLabel = "狙击"
	}
	if rangeM <= 0 {
		rangeM = prof.RangeM
	}

	switch prof.Delivery {
	case "beam":
		w.fireBeamStrikeLocked(z, a, a.X, a.Y, a.AimYaw, rangeM, math.Max(0.45, prof.WidthM), "wg_laser", color, nil, CombatOpts{
			WeaponKey:   wepKey,
			DmgMult:     dmgMult,
			SourceLabel: srcLabel,
			ArmedSkill:  armedSkill,
		}, nil)
	case "proj_shotgun":
		minP := prof.PelletsMin
		if minP <= 0 {
			minP = 5
		}
		maxP := prof.PelletsMax
		if maxP < minP {
			maxP = minP
		}
		n := minP
		if maxP > minP {
			n += w.rng.Intn(maxP - minP + 1)
		}
		spreadRad := (prof.SpreadDeg * math.Pi) / 180.0
		if spreadRad <= 0 {
			spreadRad = 0.48
		}
		for i := 0; i < n; i++ {
			off := (w.rng.Float64() - 0.5) * spreadRad
			pyaw := normalizeAngle(a.AimYaw + off)
			sx := WrapCoord(a.X+math.Cos(pyaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(pyaw)*(ActorRadius+0.25), MapSize)
			w.spawnStyledProjectileLocked(z, a, "shotgun", sx, sy, pyaw, prof.ProjectileMps, rangeM, 0.16, wepKey, dmgMult*0.32, 0, 1.0, armedSkill, "pellet", "", "", "#fde047", nil, true, 0, nil)
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 2.0})
	case "proj_gas":
		if color == "#f97316" && elem == "" {
			color = "#94a3b8"
		}
		sx := WrapCoord(a.X+math.Cos(a.AimYaw)*(ActorRadius+0.30), MapSize)
		sy := WrapCoord(a.Y+math.Sin(a.AimYaw)*(ActorRadius+0.30), MapSize)
		rad := prof.WidthM * 0.5
		if rad < 0.35 {
			rad = 0.42
		}
		w.spawnStyledProjectileLocked(z, a, "gas", sx, sy, a.AimYaw, prof.ProjectileMps, rangeM, rad, wepKey, dmgMult, 0, 1.0, armedSkill, "gas", "", "", color, nil, true, 0, nil)
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 1.6})
	case "proj_cannon":
		dist := a.LastInput.AimDistM
		if isFollowup && a.BurstRangeM > 0 {
			dist = a.BurstRangeM
		}
		if dist < 2.0 {
			dist = rangeM * 0.65
		}
		if dist > rangeM {
			dist = rangeM
		}
		blastR := prof.BlastRadiusM
		if blastR <= 0 {
			blastR = 2.4
		}
		pid := w.allocID()
		sx := WrapCoord(a.X+math.Cos(a.AimYaw)*(ActorRadius+0.30), MapSize)
		sy := WrapCoord(a.Y+math.Sin(a.AimYaw)*(ActorRadius+0.30), MapSize)
		tx := WrapCoord(a.X+math.Cos(a.AimYaw)*dist, MapSize)
		ty := WrapCoord(a.Y+math.Sin(a.AimYaw)*dist, MapSize)
		spd := prof.ProjectileMps
		if spd <= 0 {
			spd = 11.0
		}
		z.Projectiles[pid] = &Projectile{
			ID:              pid,
			OwnerID:         a.ID,
			Kind:            "cannon",
			WeaponKey:       wepKey,
			DmgMult:         dmgMult * 1.15,
			WfSpFactor:      1.0,
			Shape:           "cannon",
			Color:           "#f97316",
			RadiusM:         0.32,
			SkipMiniBlastFX: true,
			X:               sx,
			Y:               sy,
			StartX:          sx,
			StartY:          sy,
			VX:              math.Cos(a.AimYaw) * spd,
			VY:              math.Sin(a.AimYaw) * spd,
			TargetX:         tx,
			TargetY:         ty,
			LandRadiusM:     blastR,
			Lobbed:          true,
			Damage:          w.effectiveAtt(a),
			DistLeft:        dist,
			DistM:           dist,
			MaxRangeM:       dist,
			ArmedSkill:      armedSkill,
			HitIDs:          make(map[uint64]bool),
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 2.2})
	default:
		// proj_flat (wg_semi, wg_burst, wj_heavy, wb_default)
		if !isFollowup && wepKey != "WB" {
			opts := CombatOpts{
				WeaponKey:   wepKey,
				DmgMult:     dmgMult,
				SourceLabel: srcLabel,
				ArmedSkill:  armedSkill,
			}
			if w.tryLagCompBulletHit(z, a, a.AimYaw, prof.ProjectileMps, rangeM, opts) {
				z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 2.2})
				return
			}
		}
		pierceTargets := 0
		if armedSkill == "c4_sniper" {
			pierceTargets = 1
		}
		sx := WrapCoord(a.X+math.Cos(a.AimYaw)*(ActorRadius+0.25), MapSize)
		sy := WrapCoord(a.Y+math.Sin(a.AimYaw)*(ActorRadius+0.25), MapSize)
		p := w.spawnStyledProjectileLocked(z, a, "bullet", sx, sy, a.AimYaw, prof.ProjectileMps, rangeM, 0.20, wepKey, dmgMult, 0, 1.0, armedSkill, "bullet", "", "", color, nil, pierceTargets == 0, 0, nil)
		if p != nil {
			p.PierceObstacles = armedSkill == "c4_sniper"
			p.PierceRemaining = pierceTargets
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 2.2})
	}
}

func (w *SimWorld) deliverWFAttackLocked(z *MapZone, a *Actor, prof config.WeaponActionSpec, hitRatio, fatigueMult, wfFactor float64, armedSkill string, isFollowup bool) {
	wep := a.Equipment["weapon"]
	var spec *config.BarrageSpec
	if wep != nil {
		spec = wep.Barrage
	}
	rangeM := prof.RangeM
	if rangeM <= 0 {
		rangeM = 5.0
	}
	if spec != nil && spec.RangeM > 0 {
		rangeM = spec.RangeM
	}
	trueDmg := 0
	if w.isClubWeaponMatched(a) {
		trueDmg = 20
	}
	dmgMult := (0.95 + 0.15*hitRatio) * fatigueMult
	if armedSkill == "c9_heartfire" {
		dmgMult *= 1.5
		trueDmg += 20
	}

	if spec == nil || spec.Preset == "" || prof.WeaponClass == "wf_default" {
		slowSec := 0.0
		ailment := ""
		if w.isClubWeaponMatched(a) {
			slowSec = 2.5
			ailment = "i"
		}
		w.performMagicWave(z, a, rangeM*(0.85+0.15*hitRatio), math.Max(1.4, prof.WidthM), "WF_wave", CombatOpts{
			WeaponKey:   "WF",
			DmgMult:     dmgMult,
			TrueDmg:     trueDmg,
			WfSpFactor:  wfFactor,
			ExtraEx:     ailment,
			SourceLabel: "灵符波动",
			ArmedSkill:  armedSkill,
		}, trueDmg, slowSec, ailment)
		return
	}

	// Single cast shares one HitID map so multi-projectile visuals deal 1 damage instance per target unless triggered by 'r' bursts.
	sharedHit := make(map[uint64]bool)
	spd := spec.SpeedMps
	if spd <= 0 {
		spd = prof.ProjectileMps
		if spd <= 0 {
			spd = 7.5
		}
	}
	rad := spec.RadiusM
	if rad <= 0 {
		rad = 0.34
	}
	primaryCol := "#a855f7"
	if len(spec.Colors) > 0 {
		primaryCol = spec.Colors[0]
	}
	yaw := a.AimYaw

	switch spec.Preset {
	case "fan_spread":
		cnt := spec.Count
		if cnt <= 0 {
			cnt = 4
		}
		spreadRad := (spec.SpreadDeg * math.Pi) / 180.0
		if spreadRad <= 0 {
			spreadRad = 0.42
		}
		for i := 0; i < cnt; i++ {
			frac := 0.0
			if cnt > 1 {
				frac = float64(i)/float64(cnt-1) - 0.5
			}
			pyaw := normalizeAngle(yaw + frac*spreadRad)
			col := primaryCol
			if len(spec.Colors) > 0 {
				col = spec.Colors[i%len(spec.Colors)]
			}
			sx := WrapCoord(a.X+math.Cos(pyaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(pyaw)*(ActorRadius+0.25), MapSize)
			if spec.StaggerDelaySec > 0 && i > 0 {
				z.PendingBarrageShots = append(z.PendingBarrageShots, PendingBarrageShot{
					Delay: spec.StaggerDelaySec * float64(i), OwnerID: a.ID, Kind: "proj",
					X: sx, Y: sy, Yaw: pyaw, RangeM: rangeM, SpeedMps: spd, RadiusM: rad,
					DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, ArmedSkill: armedSkill,
					Shape: spec.Shape, Color: col, Colors: spec.Colors, SourceLbl: wep.Name, SharedHit: sharedHit,
				})
			} else {
				w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, pyaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "", spec.SpeedCurve, col, spec.Colors, true, 0, sharedHit)
			}
		}

	case "straight_orb":
		col := primaryCol
		if len(spec.CycleColors) > 0 {
			col = spec.CycleColors[a.WfComboToggle%len(spec.CycleColors)]
			a.WfComboToggle++
		}
		cnt := spec.Count
		if cnt <= 0 {
			cnt = 1
		}
		if spec.ScaleWithBurst && isFollowup {
			cnt = maxInt(2, cnt)
		}
		spreadRad := (spec.SpreadDeg * math.Pi) / 180.0
		for i := 0; i < cnt; i++ {
			frac := 0.0
			if cnt > 1 {
				frac = float64(i)/float64(cnt-1) - 0.5
			}
			pyaw := normalizeAngle(yaw + frac*spreadRad)
			if len(spec.CycleColors) == 0 && len(spec.Colors) > 0 && cnt > 1 {
				col = spec.Colors[i%len(spec.Colors)]
			}
			sx := WrapCoord(a.X+math.Cos(pyaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(pyaw)*(ActorRadius+0.25), MapSize)
			if spec.StaggerDelaySec > 0 && i > 0 {
				z.PendingBarrageShots = append(z.PendingBarrageShots, PendingBarrageShot{
					Delay: spec.StaggerDelaySec * float64(i), OwnerID: a.ID, Kind: "proj",
					X: sx, Y: sy, Yaw: pyaw, RangeM: rangeM, SpeedMps: spd, RadiusM: rad,
					DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, ArmedSkill: armedSkill,
					Shape: spec.Shape, SpeedCurve: spec.SpeedCurve, Color: col, Colors: spec.Colors, SourceLbl: wep.Name, SharedHit: sharedHit,
				})
			} else {
				w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, pyaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "", spec.SpeedCurve, col, spec.Colors, true, 0, sharedHit)
			}
		}

	case "helix_dual":
		switch spec.SubPattern {
		case "orb_then_needles":
			ox := WrapCoord(a.X+math.Cos(yaw)*0.75, MapSize)
			oy := WrapCoord(a.Y+math.Sin(yaw)*0.75, MapSize)
			col := primaryCol
			if len(spec.Colors) > 0 {
				col = spec.Colors[a.WfComboToggle%len(spec.Colors)]
				a.WfComboToggle++
			}
			z.Slashes = append(z.Slashes, SlashFX{ID: w.allocID(), OwnerID: a.ID, Kind: "wf_charge", Color: col, X: ox, Y: oy, Yaw: yaw, RadiusM: 0.45, TTL: math.Max(0.12, spec.DelaySec)})
			rx, ry := -math.Sin(yaw), math.Cos(yaw)
			for _, side := range []float64{-0.24, 0.24} {
				nx := WrapCoord(ox+rx*side, MapSize)
				ny := WrapCoord(oy+ry*side, MapSize)
				z.PendingBarrageShots = append(z.PendingBarrageShots, PendingBarrageShot{
					Delay: math.Max(0.10, spec.DelaySec), OwnerID: a.ID, Kind: "proj",
					X: nx, Y: ny, Yaw: yaw, RangeM: rangeM, SpeedMps: spd, RadiusM: rad,
					DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, ArmedSkill: armedSkill,
					Shape: "needle", Color: col, SourceLbl: wep.Name, SharedHit: sharedHit,
				})
			}
		case "alternate_orbit_bolt":
			idx := a.WfComboToggle % 2
			a.WfComboToggle++
			col := primaryCol
			if len(spec.Colors) > idx {
				col = spec.Colors[idx]
			}
			side := -0.48
			if idx == 1 {
				side = 0.48
			}
			rx, ry := -math.Sin(yaw), math.Cos(yaw)
			sx := WrapCoord(a.X+rx*side+math.Cos(yaw)*0.3, MapSize)
			sy := WrapCoord(a.Y+ry*side+math.Sin(yaw)*0.3, MapSize)
			w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, yaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "", "", col, spec.Colors, true, 0, sharedHit)
		case "side_converge":
			dist := clampFloat(a.LastInput.AimDistM, 2.0, rangeM)
			tx := WrapCoord(a.X+math.Cos(yaw)*dist, MapSize)
			ty := WrapCoord(a.Y+math.Sin(yaw)*dist, MapSize)
			for i, offAng := range []float64{-0.85, 0.85} {
				oyaw := normalizeAngle(yaw + offAng)
				sx := WrapCoord(a.X+math.Cos(oyaw)*0.55, MapSize)
				sy := WrapCoord(a.Y+math.Sin(oyaw)*0.55, MapSize)
				p := w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, oyaw, spd, rangeM+1.5, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "side_converge", "side_converge", primaryCol, spec.Colors, true, 0, sharedHit)
				if p != nil {
					p.TargetX, p.TargetY = tx, ty
					p.CurvePhase = float64(0)
					_ = i
				}
			}
		case "five_beams":
			bw := spec.BeamWidthM
			if bw <= 0 {
				bw = 0.28
			}
			for i := 0; i < 5; i++ {
				col := primaryCol
				if len(spec.Colors) > i {
					col = spec.Colors[i]
				}
				ang := float64(i) * (2.0 * math.Pi / 5.0)
				ox := WrapCoord(a.X+math.Cos(ang)*0.65, MapSize)
				oy := WrapCoord(a.Y+math.Sin(ang)*0.65, MapSize)
				dist := clampFloat(a.LastInput.AimDistM, 2.5, rangeM)
				tx := WrapCoord(a.X+math.Cos(yaw)*dist, MapSize)
				ty := WrapCoord(a.Y+math.Sin(yaw)*dist, MapSize)
				byaw := math.Atan2(WrapDelta(ty-oy, MapSize), WrapDelta(tx-ox, MapSize))
				w.fireBeamStrikeLocked(z, a, ox, oy, byaw, rangeM, bw, "wf_beam", col, spec.Colors, CombatOpts{
					WeaponKey: "WF", DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, SourceLabel: wep.Name, ArmedSkill: armedSkill,
				}, sharedHit)
			}
		default: // "helix"
			rx, ry := -math.Sin(yaw), math.Cos(yaw)
			for i := 0; i < 2; i++ {
				col := primaryCol
				if len(spec.Colors) > i {
					col = spec.Colors[i]
				}
				side := -0.22
				phase := 0.0
				if i == 1 {
					side = 0.22
					phase = math.Pi
				}
				sx := WrapCoord(a.X+rx*side+math.Cos(yaw)*0.3, MapSize)
				sy := WrapCoord(a.Y+ry*side+math.Sin(yaw)*0.3, MapSize)
				p := w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, yaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "helix", "helix", col, spec.Colors, true, 0, sharedHit)
				if p != nil {
					p.CurvePhase = phase
				}
			}
		}

	case "beam_delay":
		bw := spec.BeamWidthM
		if bw <= 0 {
			bw = math.Max(0.85, prof.WidthM)
		}
		if spec.SubPattern == "advancing_wave" {
			steps := 3
			segLen := rangeM / float64(steps)
			for i := 0; i < steps; i++ {
				px := WrapCoord(a.X+math.Cos(yaw)*segLen*float64(i), MapSize)
				py := WrapCoord(a.Y+math.Sin(yaw)*segLen*float64(i), MapSize)
				z.PendingBarrageShots = append(z.PendingBarrageShots, PendingBarrageShot{
					Delay: 0.07 * float64(i), OwnerID: a.ID, Kind: "beam",
					X: px, Y: py, Yaw: yaw, RangeM: segLen + 0.5, WidthM: bw,
					DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, ArmedSkill: armedSkill,
					Shape: spec.Shape, Color: primaryCol, Colors: spec.Colors, SourceLbl: wep.Name, SharedHit: sharedHit,
				})
			}
			return
		}
		delay := spec.DelaySec
		if delay <= 0 {
			w.fireBeamStrikeLocked(z, a, a.X, a.Y, yaw, rangeM, bw, spec.Shape, primaryCol, spec.Colors, CombatOpts{
				WeaponKey: "WF", DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, SourceLabel: wep.Name, ArmedSkill: armedSkill,
			}, sharedHit)
			return
		}
		ox := WrapCoord(a.X+math.Cos(yaw)*0.65, MapSize)
		oy := WrapCoord(a.Y+math.Sin(yaw)*0.65, MapSize)
		z.Slashes = append(z.Slashes, SlashFX{ID: w.allocID(), OwnerID: a.ID, Kind: "wf_charge", Color: primaryCol, Colors: spec.Colors, X: ox, Y: oy, Yaw: yaw, RadiusM: bw * 0.45, TTL: delay})
		z.PendingBarrageShots = append(z.PendingBarrageShots, PendingBarrageShot{
			Delay: delay, OwnerID: a.ID, Kind: "beam",
			X: a.X, Y: a.Y, Yaw: yaw, RangeM: rangeM, WidthM: bw,
			DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, ArmedSkill: armedSkill,
			Shape: spec.Shape, Color: primaryCol, Colors: spec.Colors, SourceLbl: wep.Name, SharedHit: sharedHit,
		})

	case "speed_curve_knife":
		sx := WrapCoord(a.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
		sy := WrapCoord(a.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
		w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, yaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, spec.SpeedCurve, spec.SpeedCurve, primaryCol, spec.Colors, true, 0, sharedHit)

	case "reverse_converge":
		cnt := spec.Count
		if cnt <= 0 {
			cnt = 4
		}
		spreadRad := (spec.SpreadDeg * math.Pi) / 180.0
		if spreadRad <= 0 {
			spreadRad = 0.38
		}
		revYaw := normalizeAngle(yaw + math.Pi)
		for i := 0; i < cnt; i++ {
			frac := 0.0
			if cnt > 1 {
				frac = float64(i)/float64(cnt-1) - 0.5
			}
			syaw := normalizeAngle(yaw + frac*spreadRad)
			sx := WrapCoord(a.X+math.Cos(syaw)*rangeM, MapSize)
			sy := WrapCoord(a.Y+math.Sin(syaw)*rangeM, MapSize)
			pyaw := normalizeAngle(revYaw + frac*spreadRad)
			w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, pyaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "reverse", "", primaryCol, spec.Colors, true, 0, sharedHit)
		}

	case "homing_surround":
		var best *Actor
		bestD2 := rangeM * rangeM
		for _, cid := range z.Grid.QueryRadius(a.X, a.Y, rangeM) {
			if cid == a.ID {
				continue
			}
			cand := w.actors[cid]
			if cand == nil || !cand.Alive || cand.MapID != z.Meta.ID || cand.PhaseLeft > 0 || isTeleportInvuln(cand) || areTeammates(a, cand) || w.isHiddenFrom(cand, a, TorusDistSq(a.X, a.Y, cand.X, cand.Y, MapSize)) {
				continue
			}
			d2 := TorusDistSq(a.X, a.Y, cand.X, cand.Y, MapSize)
			if d2 < bestD2 {
				bestD2 = d2
				best = cand
			}
		}
		if best == nil {
			sx := WrapCoord(a.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
			w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, yaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, "knife", "", "", primaryCol, spec.Colors, true, 0, sharedHit)
			return
		}
		ang := w.rng.Float64() * 2.0 * math.Pi
		spawnR := 2.0
		sx := WrapCoord(best.X+math.Cos(ang)*spawnR, MapSize)
		sy := WrapCoord(best.Y+math.Sin(ang)*spawnR, MapSize)
		inYaw := normalizeAngle(ang + math.Pi)
		w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, inYaw, spd, spawnR+1.2, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, "knife", "", "", primaryCol, spec.Colors, true, 0, sharedHit)

	case "lob_explode_wave":
		blastR := spec.BlastRadiusM
		if blastR <= 0 {
			blastR = 1.8
		}
		switch spec.SubPattern {
		case "multi_step_blast":
			segs := 4
			if hasFlagToken(wep.Flags, "r") {
				segs = clampInt(3+a.Proficiencies["WF"]/150, 3, 6)
			}
			totalDelay := spec.DelaySec
			if totalDelay <= 0 {
				totalDelay = 0.30
			}
			stepDist := rangeM / float64(segs)
			stepDelay := totalDelay / float64(segs)
			for i := 0; i < segs; i++ {
				dist := stepDist * float64(i+1)
				px := WrapCoord(a.X+math.Cos(yaw)*dist, MapSize)
				py := WrapCoord(a.Y+math.Sin(yaw)*dist, MapSize)
				col := primaryCol
				if len(spec.Colors) > 0 {
					col = spec.Colors[i%len(spec.Colors)]
				}
				z.PendingBarrageShots = append(z.PendingBarrageShots, PendingBarrageShot{
					Delay: stepDelay * float64(i), OwnerID: a.ID, Kind: "blast",
					X: px, Y: py, RadiusM: blastR,
					DmgMult: dmgMult, TrueDmg: trueDmg, WfSpFactor: wfFactor, ArmedSkill: armedSkill,
					Color: col, SourceLbl: wep.Name, SharedHit: sharedHit,
				})
			}
		case "end_blast":
			sx := WrapCoord(a.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
			w.spawnStyledProjectileLocked(z, a, "wf_orb", sx, sy, yaw, spd, rangeM, rad, "WF", dmgMult, trueDmg, wfFactor, armedSkill, spec.Shape, "end_blast", "", primaryCol, spec.Colors, true, blastR, sharedHit)
		default: // "lob_blast" (St. Elmo Pillar)
			dist := clampFloat(a.LastInput.AimDistM, 1.8, rangeM)
			tx := WrapCoord(a.X+math.Cos(yaw)*dist, MapSize)
			ty := WrapCoord(a.Y+math.Sin(yaw)*dist, MapSize)
			sx := WrapCoord(a.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
			pid := w.allocID()
			z.Projectiles[pid] = &Projectile{
				ID: pid, OwnerID: a.ID, Kind: "wf_orb", WeaponKey: "WF",
				DmgMult: dmgMult, WfSpFactor: wfFactor, Shape: spec.Shape, Color: primaryCol, Colors: spec.Colors, RadiusM: rad,
				X: sx, Y: sy, StartX: sx, StartY: sy, VX: math.Cos(yaw) * spd, VY: math.Sin(yaw) * spd,
				TargetX: tx, TargetY: ty, LandRadiusM: blastR, Lobbed: true,
				TrueDamage: trueDmg, DistLeft: dist, DistM: dist, MaxRangeM: dist, ArmedSkill: armedSkill,
				SharedHitIDs: sharedHit, HitIDs: make(map[uint64]bool),
			}
		}
	}
}

func (w *SimWorld) actorScopeFogRadiusLocked(a *Actor) float64 {
	if a == nil {
		return 0
	}
	prof := w.weaponProfileForActor(a)
	return prof.ScopeFogRadiusM
}

func (w *SimWorld) actorProtocolSelfExtrasLocked(a *Actor, view *protocol.ActorView, prof config.WeaponActionSpec) {
	if a == nil || view == nil {
		return
	}
	view.WeaponClass = prof.WeaponClass
	view.ScopeFogRadiusM = prof.ScopeFogRadiusM
	view.BrickChaseLeft = a.BrickChaseLeft
	if wep := a.Equipment["weapon"]; wep != nil && wep.Barrage != nil {
		view.OrbitVisual = wep.Barrage.OrbitVisual
	}
	if a.IsAtkCharging && prof.ChargeMaxSec > 0 {
		view.AttackCharging = true
		view.AttackChargePct = clampFloat(a.AtkChargeElapsed/prof.ChargeMaxSec, 0, 1)
	}
}
