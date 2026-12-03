package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// CombatFloat represents a short-lived floating damage or combat status tag in world coordinates.
type CombatFloat struct {
	ID    uint64
	X, Y  float64
	Text  string
	Color string // "phys" | "elem" | "crit" | "shield" | "recoil" | "heal"
	Tags  []string
	TTL   float64
}

// CombatOpts configures an authoritative PHPDTS-2D hit settlement invocation.
type CombatOpts struct {
	WeaponKey         string  // Override weapon kind prefix (e.g. "WK", "WP", "WG", "WJ", "WC", "WD", "WF", "WN")
	IsGunButt         bool    // True when empty WG/WJ uses emergency gun-butt melee (WP, wepe/5)
	DmgMult           float64 // Skill / combo / burst multiplier (default 1.0)
	TrueDmg           int     // Flat bonus true damage after physical mitigation
	WfSpFactor        float64 // For WF: 0.5..1.0 based on SP spent (default 1.0 when <= 0 and not WF, or 0.5)
	ExtraEx           string  // Extra elemental flags (e.g. "u" for WD blast, "i" for WF wave)
	SourceLabel       string  // Display action label in logs
	AllowMeleeWear    bool    // True for WK/WP hits (never true for empty whiffs)
	SkipMultiHit      bool    // True for follow-up burst strikes
	ArmedSkill        string  // Pre-armed battle skill ("c1_stalk", "c2_butcher", etc.)
	DistM             float64 // Distance in meters between attacker and target
	StealthBlastBonus float64 // Additional damage multiplier from stealth first-strike (c5_sneak)
	HighExplosive     bool    // Bypasses mitigation/shields (c5_higheg)
	EnchantBonusEx    string  // Chosen c3_enchant element ("u"|"i"|"p"|"e"|"w"|"d")
	SkipMiniBlastVFX  bool    // True when caller (wd_mine / wg_cannon) spawns its own AOE explosion VFX/SFX
}

// CombatOutcome summarizes the resolved 8-stage PHPDTS-2D combat exchange for callers and tests.
type CombatOutcome struct {
	Skipped           bool
	PhysicalDmg       int
	ElemDmg           int
	FinalDmg          int
	RecoilDmg         int
	BaseAtt           float64
	BaseDef           float64
	HitRatio          float64
	Pierced           bool
	ExPierced         bool
	Nullified         bool
	DefHalved         bool
	ImpactTriggered   bool
	DamageControlled  bool
	SkillDrained      bool
	SoulDrained       bool
	MindDrained       bool
	InflictedAilments []string
	InflictedInjury   string
	ArmorDamagedSlot  string
	ArmorBrokenName    string
	WeaponBroken       bool
	MiniBlastTriggered bool
	Tags               []string
	SummaryLog        string
}

var injuryNames = map[string]string{
	"h": "头部",
	"b": "胸部",
	"a": "腕部",
	"f": "足部",
}

var ailmentNames = map[string]string{
	"p": "中毒",
	"u": "烧伤",
	"i": "冻结",
	"e": "麻痹",
	"w": "混乱",
}

var armorSlotOrder = []string{"body", "head", "arm", "foot"}

func injuryPartToSlot(part string) string {
	switch part {
	case "b":
		return "body"
	case "h":
		return "head"
	case "a":
		return "arm"
	case "f":
		return "foot"
	default:
		return "body"
	}
}

func mathKeyForWeapon(wepKey string) string {
	switch {
	case strings.HasPrefix(wepKey, "WK"):
		return "K"
	case strings.HasPrefix(wepKey, "WP"):
		return "P"
	case strings.HasPrefix(wepKey, "WN"):
		return "N"
	case strings.HasPrefix(wepKey, "WC"):
		return "C"
	case strings.HasPrefix(wepKey, "WB"):
		return "B"
	case strings.HasPrefix(wepKey, "WG"):
		return "G"
	case strings.HasPrefix(wepKey, "WJ"):
		return "J"
	case strings.HasPrefix(wepKey, "WD"):
		return "D"
	case strings.HasPrefix(wepKey, "WF"):
		return "F"
	default:
		return "N"
	}
}

func profKeyForWeapon(wepKey string) string {
	switch {
	case strings.HasPrefix(wepKey, "WK"):
		return "WK"
	case strings.HasPrefix(wepKey, "WP"), strings.HasPrefix(wepKey, "WN"):
		return "WP"
	case strings.HasPrefix(wepKey, "WC"), strings.HasPrefix(wepKey, "WB"):
		return "WC"
	case strings.HasPrefix(wepKey, "WG"), strings.HasPrefix(wepKey, "WJ"):
		return "WG"
	case strings.HasPrefix(wepKey, "WD"):
		return "WD"
	case strings.HasPrefix(wepKey, "WF"):
		return "WF"
	default:
		return "WP"
	}
}

func hasFlagToken(flags []string, tok string) bool {
	for _, f := range flags {
		if f == tok {
			return true
		}
	}
	return false
}

func collectFlagsFromSlots(eq map[string]*config.ItemSpec, slots []string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, slot := range slots {
		it := eq[slot]
		if it == nil {
			continue
		}
		for _, f := range it.Flags {
			if f != "" && !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	return out
}

func appendUniqueAilment(cur, add string) (string, bool) {
	if add == "" || strings.Contains(cur, add) {
		return cur, false
	}
	return cur + add, true
}

func (w *SimWorld) weaponCycleNorm(wepKey string) float64 {
	if w.gd == nil {
		return 1.0
	}
	prof, ok := w.gd.Weapons.Profiles[wepKey]
	if !ok {
		return 1.0
	}
	cycle := prof.WindupSec + prof.RecoverySec
	norm := cycle / 0.55
	if norm < 0.55 {
		norm = 0.55
	} else if norm > 1.35 {
		norm = 1.35
	}
	return norm
}

// ComputeHitRatio converts legacy PHPDTS hitrate + HitrateMaxObbs + InfHtrP + snowstorm bonus
// into a continuous 2D action performance scalar in [0.45, 1.0].
func (w *SimWorld) ComputeHitRatio(a *Actor, wepKey string) float64 {
	if a == nil || w.gd == nil {
		return 1.0
	}
	mk := mathKeyForWeapon(wepKey)
	pk := profKeyForWeapon(wepKey)
	baseObbs, ok := w.gd.CombatMath.HitrateObbs[mk]
	if !ok {
		baseObbs = 75
	}
	maxObbs, ok := w.gd.CombatMath.HitrateMaxObbs[mk]
	if !ok || maxObbs <= 0 {
		return 1.0
	}
	rate := w.gd.CombatMath.HitrateR[mk]
	skill := a.Proficiencies[pk]

	eff := float64(baseObbs) + float64(skill)*rate
	if w.Match.WeatherID == 12 { // 暴风雪 +20
		eff += 20
	}
	if eff > float64(maxObbs) {
		eff = float64(maxObbs)
	}
	// Apply injury & ailment hitrate penalties (e, i in ailments; h in injuries)
	for _, r := range a.Injuries {
		if mult, exists := w.gd.CombatMath.InfHtrP[string(r)]; exists && mult > 0 {
			eff *= mult
		}
	}
	for _, r := range a.Ailments {
		if mult, exists := w.gd.CombatMath.InfHtrP[string(r)]; exists && mult > 0 {
			eff *= mult
		}
	}
	ratio := eff / float64(maxObbs)
	if ratio < 0.45 {
		ratio = 0.45
	} else if ratio > 1.0 {
		ratio = 1.0
	}
	return ratio
}

func (w *SimWorld) applyWeatherPlsMult(mapID int, base, weatherMod int, plsMods []int) float64 {
	plsMod := 0
	if mapID >= 0 && mapID < len(plsMods) {
		plsMod = plsMods[mapID]
	}
	mult := 1.0 + float64(weatherMod+plsMod)/100.0
	if mult < 0.1 {
		mult = 0.1
	}
	return float64(base) * mult
}

func (w *SimWorld) computeBaseAttackForCombat(att *Actor, wepe int, wepKey string, isGunButt bool) float64 {
	pk := profKeyForWeapon(wepKey)
	skill := att.Proficiencies[pk]

	wepeT := wepe * 2
	switch {
	case isGunButt:
		// 2D Gun-butt rule: treated as a 0-effect blunt WP melee (no firearm panel stats)
		wepeT = 0
	case wepKey == "WN":
		wepeT = int(math.Round(float64(skill) * 2.0 / 3.0))
	case wepKey == "WG", wepKey == "WJ":
		wepeT = wepe
	}

	raw := att.BaseAtt + wepeT
	weatherMod := 0
	if w.Match.WeatherID >= 0 && w.Match.WeatherID < len(w.gd.CombatMath.WeatherAttackModifier) {
		weatherMod = w.gd.CombatMath.WeatherAttackModifier[w.Match.WeatherID]
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[att.StanceIdx]]
	attF := w.applyWeatherPlsMult(att.MapID, raw, weatherMod, w.gd.CombatMath.PlsAttackModifier)
	if stance.AttackMult > 0 {
		attF *= stance.AttackMult
	}
	for _, r := range att.Injuries {
		if m, ok := w.gd.CombatMath.InfAttP[string(r)]; ok && m > 0 {
			attF *= m
		}
	}
	for _, r := range att.Ailments {
		if m, ok := w.gd.CombatMath.InfAttP[string(r)]; ok && m > 0 {
			attF *= m
		}
	}
	if attF < 1.0 {
		attF = 1.0
	}
	return attF
}

func calcClub1WeaponDef(target *Actor) int {
	if target == nil || target.ClubID != 1 {
		return 0
	}
	wep := target.Equipment["weapon"]
	if wep == nil || !strings.HasPrefix(strings.ToUpper(wep.Kind), "WP") || wep.Effect <= 0 {
		return 0
	}
	bonus := (wep.Effect * 40) / 100
	if bonus > 2000 {
		bonus = 2000
	}
	return bonus
}

func (w *SimWorld) computeBaseDefForCombat(target *Actor, halveEquipDef bool) float64 {
	equipDef := 0
	for _, slot := range armorSlotOrder {
		if eq := target.Equipment[slot]; eq != nil {
			equipDef += eq.Effect
		}
	}
	if halveEquipDef {
		equipDef = equipDef / 2
	}
	raw := target.BaseDef + equipDef + calcClub1WeaponDef(target)
	weatherMod := 0
	if w.Match.WeatherID >= 0 && w.Match.WeatherID < len(w.gd.CombatMath.WeatherDefendModifier) {
		weatherMod = w.gd.CombatMath.WeatherDefendModifier[w.Match.WeatherID]
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[target.StanceIdx]]
	defF := w.applyWeatherPlsMult(target.MapID, raw, weatherMod, w.gd.CombatMath.PlsDefendModifier)
	if stance.DefenseMult > 0 {
		defF *= stance.DefenseMult
	}
	if target.IsCharging {
		defF *= 1.35
	}
	for _, r := range target.Injuries {
		if m, ok := w.gd.CombatMath.InfDefP[string(r)]; ok && m > 0 {
			defF *= m
		}
	}
	for _, r := range target.Ailments {
		if m, ok := w.gd.CombatMath.InfDefP[string(r)]; ok && m > 0 {
			defF *= m
		}
	}
	if defF < 0.01 {
		defF = 0.01
	}
	return defF
}

const LegacyBaseExp = 9

func (w *SimWorld) expToNextLevel(level int) int {
	if level < 0 {
		level = 0
	}
	return (2*level + 1) * LegacyBaseExp
}

func calcLegacyKillExp(attLevel, targetLevel int) int {
	expUp := int(math.Round(float64(targetLevel-attLevel) / 3.0))
	if expUp < 1 {
		expUp = 1
	}
	return expUp
}

func clubProfKey(clubID int) string {
	switch clubID {
	case 1:
		return "WP"
	case 2:
		return "WK"
	case 3:
		return "WC"
	case 4:
		return "WG"
	case 5:
		return "WD"
	case 9:
		return "WF"
	default:
		return ""
	}
}

func (w *SimWorld) checkLevelUpLocked(a *Actor) {
	if a == nil || !a.Alive || a.Level >= 255 {
		return
	}
	upExp := w.expToNextLevel(a.Level)
	if a.Exp < upExp {
		return
	}
	lvup := 1 + (a.Exp-upExp)/(2*LegacyBaseExp)
	if lvup > 255-a.Level {
		lvup = 255 - a.Level
	}
	if lvup <= 0 {
		return
	}

	pk := clubProfKey(a.ClubID)
	lvupHP, lvupSP, lvupAtt, lvupDef, lvupSkill, lvupSPRef := 0, 0, 0, 0, 0, 0
	for i := 0; i < lvup; i++ {
		lvupHP += 8 + w.rng.Intn(3)
		lvupSP += 4 + w.rng.Intn(3)
		lvupAtt += 2 + w.rng.Intn(3)
		lvupDef += 3 + w.rng.Intn(3)
		switch pk {
		case "WF":
			lvupSkill += 3 + w.rng.Intn(3)
		case "WD":
			lvupSkill += 6 + w.rng.Intn(3)
		case "WP", "WK", "WC", "WG":
			lvupSkill += 4 + w.rng.Intn(3)
		}
		lvupSPRef += int(math.Round(float64(a.MaxSP) * 0.1))
	}

	a.Level += lvup
	if a.Level >= 255 {
		a.Level = 255
		a.Exp = w.expToNextLevel(255)
	}
	a.HP += lvupHP
	a.MaxHP += lvupHP
	a.SP += lvupSP
	a.MaxSP += lvupSP
	a.BaseAtt += lvupAtt
	a.BaseDef += lvupDef
	a.SkillPoints += lvup
	if pk != "" {
		if a.Proficiencies == nil {
			a.Proficiencies = make(map[string]int)
		}
		a.Proficiencies[pk] += lvupSkill
	}
	a.SP = minInt(a.MaxSP, a.SP+lvupSPRef)

	if !a.IsBot {
		skLog := ""
		if pk != "" {
			skLog = fmt.Sprintf("，%s熟 +%d", pk, lvupSkill)
		}
		w.pushLog(a.ID, "combat", fmt.Sprintf("你升了 %d 级（Lv.%d）！生命上限 +%d，体力上限 +%d，攻击 +%d，防御 +%d%s，获得了 %d 点技能点！",
			lvup, a.Level, lvupHP, lvupSP, lvupAtt, lvupDef, skLog, lvup))
	}
}

func (w *SimWorld) checkDamageRecordLocked(att, target *Actor, dmg int) {
	if dmg < 500 || att == nil || att.IsBot {
		return
	}
	if dmg > w.Match.HighDamage {
		w.Match.HighDamage = dmg
		w.Match.HighPlayer = att.Name
	}
	tierMsg := ""
	switch {
	case dmg >= 500000:
		tierMsg = fmt.Sprintf("【奇迹级一击】%s 对 %s 轰出了毁天灭地的 %d 点伤害！", att.Name, target.Name, dmg)
	case dmg >= 50000:
		tierMsg = fmt.Sprintf("【超神级一击】%s 对 %s 造成了震撼全场的 %d 点伤害！", att.Name, target.Name, dmg)
	case dmg >= 10000:
		tierMsg = fmt.Sprintf("【破万伤害】%s 对 %s 造成 %d 点恐怖伤害！", att.Name, target.Name, dmg)
	case dmg >= 5000:
		tierMsg = fmt.Sprintf("【高伤警报】%s 对 %s 造成 %d 点毁灭性打击！", att.Name, target.Name, dmg)
	case dmg >= 2000:
		tierMsg = fmt.Sprintf("【重创播报】%s 对 %s 造成 %d 点巨额伤害！", att.Name, target.Name, dmg)
	case dmg >= 1000:
		tierMsg = fmt.Sprintf("【破千伤害】%s 对 %s 造成 %d 点高额伤害！", att.Name, target.Name, dmg)
	case dmg >= 500:
		tierMsg = fmt.Sprintf("【战况高伤】%s 对 %s 造成 %d 点打击！", att.Name, target.Name, dmg)
	}
	if tierMsg != "" {
		w.broadcastGlobalLog("broadcast", tierMsg)
	}
}

// ResolveCombatHit executes the full 8-stage PHPDTS-2D combat settlement pipeline.
func (w *SimWorld) ResolveCombatHit(att, target *Actor, opts CombatOpts) CombatOutcome {
	out := CombatOutcome{}
	if target == nil || !target.Alive || isActorPhasedOrGhost(target) || areTeammates(att, target) {
		out.Skipped = true
		return out
	}

	if target.Alive && target.ClubID == 9 && w.isClubWeaponMatched(target) {
		spiritLv := clampInt(target.SkillLevels["c9_spirit"], 0, 3)
		evadePct := []int{0, 4, 8, 12}[spiritLv]
		if evadePct > 0 && w.rng.Intn(100) < evadePct {
			out.Nullified = true
			target.ShieldFlashLeft = 0.45
			if z := w.zones[target.MapID]; z != nil {
				z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: target.X, Y: WrapCoord(target.Y-0.4, MapSize), Text: "灵力闪避", Color: "shield", TTL: 0.9})
			}
			if !target.IsBot {
				w.pushLog(target.ID, "combat", "「灵力」偏移来袭攻击，成功闪避了伤害！")
			}
			return out
		}
	}

	// Stage 0: Interrupts & hit timestamp
	target.LastDamagedAgo = 0
	target.HealRegenAccum = 0
	if target.TeleportActive && target.TeleportLeft > 3.0 {
		target.TeleportActive = false
		target.TeleportLeft = 0
		if !target.IsBot {
			w.pushLog(target.ID, "combat", "受击打断了跨图传送施法！")
		}
	}
	if target.Channel.Active && target.Channel.DamageCancels {
		lbl := target.Channel.Label
		target.Channel = ChannelState{}
		if !target.IsBot {
			w.pushLog(target.ID, "combat", fmt.Sprintf("受击打断了 %s！", lbl))
		}
	}

	if opts.DmgMult <= 0 {
		opts.DmgMult = 1.0
	}

	wepKey := opts.WeaponKey
	if wepKey == "" {
		if att != nil {
			wepKey = w.equippedWeaponKey(att)
		} else {
			wepKey = "WN"
		}
	}
	mk := mathKeyForWeapon(wepKey)
	pk := profKeyForWeapon(wepKey)

	wepe := 0
	wepInfinite := false
	wepName := wepKey
	if att != nil {
		if wep := att.Equipment["weapon"]; wep != nil {
			wepe = wep.Effect
			wepInfinite = wep.Stack < 0
			if wep.Name != "" {
				wepName = wep.Name
			}
		}
	}
	if opts.IsGunButt {
		wepe = 0
		wepInfinite = false
		wepKey = "WP"
		mk = "P"
		pk = "WP"
		wepName += "(枪托)"
	}

	// Stage 1: Collect flags & apply Three Drains (+ / * / -)
	var attWepFlags, attArmorFlags []string
	if att != nil {
		if opts.IsGunButt {
			// Gun-butt strips all firearm weapon attributes/flags; only accessory attributes apply
			attWepFlags = collectFlagsFromSlots(att.Equipment, []string{"accessory"})
		} else {
			attWepFlags = collectFlagsFromSlots(att.Equipment, []string{"weapon", "accessory"})
		}
		attArmorFlags = collectFlagsFromSlots(att.Equipment, []string{"body", "head", "arm", "foot"})
	}
	defWepFlags := collectFlagsFromSlots(target.Equipment, []string{"weapon", "accessory"})
	defArmorFlags := collectFlagsFromSlots(target.Equipment, []string{"body", "head", "arm", "foot", "accessory"})

	hasSkillDrain := hasFlagToken(attWepFlags, "+") || hasFlagToken(attArmorFlags, "+") || hasFlagToken(defWepFlags, "+") || hasFlagToken(defArmorFlags, "+")
	hasSoulDrain := hasFlagToken(attWepFlags, "*") || hasFlagToken(attArmorFlags, "*") || hasFlagToken(defWepFlags, "*") || hasFlagToken(defArmorFlags, "*")
	hasMindDrain := hasFlagToken(attWepFlags, "-") || hasFlagToken(attArmorFlags, "-") || hasFlagToken(defWepFlags, "-") || hasFlagToken(defArmorFlags, "-")

	if hasSkillDrain {
		out.SkillDrained = true
		out.Tags = append(out.Tags, "技抽")
	}
	if hasSoulDrain {
		out.SoulDrained = true
		attWepFlags = nil
		defWepFlags = nil
		out.Tags = append(out.Tags, "魂抽")
	}
	if hasMindDrain {
		out.MindDrained = true
		attArmorFlags = nil
		defArmorFlags = nil
		out.Tags = append(out.Tags, "心抽")
	}

	wepSkill := 20
	if att != nil {
		wepSkill = att.Proficiencies[pk]
		if wepSkill < 1 {
			wepSkill = 1
		}
		if hasSkillDrain {
			wepSkill = maxInt(1, int(math.Round(math.Sqrt(float64(wepSkill)))))
		}
		out.HitRatio = w.ComputeHitRatio(att, wepKey)
	} else {
		out.HitRatio = 1.0
	}

	// Stage 2: Impact ('N'), BaseAttack, BaseDefense & Core Physical Damage
	if hasFlagToken(attWepFlags, "N") && w.rng.Intn(100) < 20 {
		out.ImpactTriggered = true
		out.Tags = append(out.Tags, "冲击!")
	}

	baseAtt := 25.0
	if att != nil {
		baseAtt = w.computeBaseAttackForCombat(att, wepe, wepKey, opts.IsGunButt)
	}
	baseDef := w.computeBaseDefForCombat(target, out.ImpactTriggered)
	out.BaseAtt = baseAtt
	out.BaseDef = baseDef

	// Collect pre-armed skill bonuses and passive multipliers
	physMult := 1.0
	elemMult := 1.0
	finalMult := 1.0
	ignoreHalfDef := false
	ignoreAllDef := opts.HighExplosive
	forceClub1Crit := false
	extraBreakPasses := 0
	butcherWearHalf := false
	if opts.ArmedSkill != "" && att != nil {
		switch opts.ArmedSkill {
		case "c1_stalk":
			forceClub1Crit = true
			refundWeaponCFlagRage(att, 25)
			out.Tags = append(out.Tags, "偷袭")
		case "c1_bjack":
			forceClub1Crit = true
			spLost := maxInt(0, target.MaxSP-target.SP)
			opts.TrueDmg += spLost
			refundWeaponCFlagRage(att, 85)
			out.Tags = append(out.Tags, "闷棍")
		case "c2_butcher":
			opts.TrueDmg += 30 + att.Level
			butcherWearHalf = true
			refundWeaponCFlagRage(att, 5)
			out.Tags = append(out.Tags, "解牛")
		case "c2_raiding":
			finalMult *= 1.40
			ignoreHalfDef = true
			refundWeaponCFlagRage(att, 70)
			out.Tags = append(out.Tags, "强袭")
		case "c3_potential":
			physMult *= 1.30
			refundWeaponCFlagRage(att, 70)
			out.Tags = append(out.Tags, "潜能")
		case "c4_aiming":
			physMult *= 1.25
			refundWeaponCFlagRage(att, 20)
			out.Tags = append(out.Tags, "瞄准")
		case "c4_roar":
			physMult *= 1.20
			elemMult *= 1.80
			extraBreakPasses += 2
			refundWeaponCFlagRage(att, 75)
			out.Tags = append(out.Tags, "咆哮")
		case "c4_sniper":
			physMult *= 1.80
			if w.rng.Intn(100) < 90 {
				out.Pierced = true
				out.Tags = append(out.Tags, "穿杨贯穿!")
			}
			refundWeaponCFlagRage(att, 95)
		case "c5_higheg":
			ignoreAllDef = true
			refundWeaponCFlagRage(att, 40)
			out.Tags = append(out.Tags, "高能无视!")
		case "c5_double":
			out.Tags = append(out.Tags, "双响")
		case "c9_lb":
			physMult *= 2.0
			if hasFlagToken(attWepFlags, "c") {
				att.Rage = minInt(255, att.Rage+6)
			}
			refundWeaponCFlagRage(att, 40)
			out.Tags = append(out.Tags, "必杀×2")
		case "c9_heartfire":
			finalMult *= 2.0
			refundWeaponCFlagRage(att, 60)
			out.Tags = append(out.Tags, "心火×2")
		}
	}

	skillDmg := w.gd.CombatMath.SkillDmg[mk]
	if skillDmg <= 0 {
		skillDmg = 0.6
	}
	cycleNorm := w.weaponCycleNorm(wepKey)
	flucPct := w.gd.CombatMath.DmgFluc[mk]
	flucMaxAdd := 0
	if att != nil && att.ClubID == 2 && wepKey == "WK" {
		_, fAdd, _, _ := calcClub2IntuitVars(att.SkillLevels["c2_intuit"])
		flucMaxAdd = fAdd
	}
	flucFactor := 1.0
	if flucPct > 0 || flucMaxAdd > 0 {
		minDelta := -flucPct
		maxDelta := flucPct + flucMaxAdd
		if att != nil && att.ClubID == 2 && wepKey == "WK" && att.Level >= 15 {
			minDelta = 0 // c2_master 舞钢：浮动不取负值
		}
		if maxDelta < minDelta {
			maxDelta = minDelta
		}
		delta := float64(minDelta+w.rng.Intn(maxDelta-minDelta+1)) / 100.0
		flucFactor = 1.0 + delta
	}
	rollVariance := 0.85 + w.rng.Float64()*0.15
	if att != nil && att.ClubID == 2 && wepKey == "WK" && att.Level >= 15 {
		if rollVariance < 1.0 {
			rollVariance = 1.0
		}
	}

	physF := (baseAtt / baseDef) * float64(wepSkill) * skillDmg * cycleNorm * flucFactor * rollVariance * opts.DmgMult * physMult

	if att != nil {
		// Club 1 c1_crit (猛击)
		if att.ClubID == 1 && wepKey == "WP" && (forceClub1Crit || w.rng.Intn(100) < 25) {
			clv := clampInt(att.SkillLevels["c1_crit"], 0, 2)
			attGain := []float64{0.20, 0.50, 0.80}[clv]
			stunT := []float64{1.0, 1.0, 2.0}[clv]
			physF *= (1.0 + attGain)
			target.StunLeft = math.Max(target.StunLeft, stunT)
			out.Tags = append(out.Tags, fmt.Sprintf("猛击眩晕%.0fs!", stunT))
		}
		// Club 2 c2_intuit crit
		if att.ClubID == 2 && wepKey == "WK" {
			_, _, critPct, _ := calcClub2IntuitVars(att.SkillLevels["c2_intuit"])
			if critPct > 0 && w.rng.Intn(100) < critPct {
				physF *= 1.35
				out.Tags = append(out.Tags, "直感会心")
			}
		}
		// Club 3 c3_pitchpow + c3_numerous + c3_enchant explosion bonus
		if att.ClubID == 3 && wepKey == "WC" {
			if lv3 := clampInt(att.SkillLevels["c3_pitchpow"], 0, 6); lv3 > 0 {
				physF *= (1.0 + 0.03*float64(lv3))
			}
			if w.isSkillActiveUnlocked(att, 3, "c3_numerous") && att.SkillUses["c3_enchant"] > 0 {
				bonus := 0.02 * float64(att.SkillUses["c3_enchant"])
				physF *= (1.0 + bonus)
				out.Tags = append(out.Tags, fmt.Sprintf("百出+%.0f%%", bonus*100))
			}
			if opts.EnchantBonusEx == "d" {
				physF *= 1.25
				out.Tags = append(out.Tags, "附魔爆裂!")
			}
		}
		// Club 4 c4_stable stationary 1.0s steady aim bonus
		if steadyPct := calcClub4SteadyPct(att); steadyPct > 0 {
			physF *= (1.0 + steadyPct)
			out.Tags = append(out.Tags, fmt.Sprintf("静息+%.0f%%", steadyPct*100))
		}
	}

	// Infinite durability melee ('WK'/'WP' with Stack == -1) trades durability for reduced damage
	if (wepKey == "WK" || wepKey == "WP") && wepInfinite && !opts.IsGunButt && att != nil && !att.IsBot {
		physF *= 0.75
	}

	// Legacy WJ / WF physical damage rules
	if wepKey == "WJ" && !opts.IsGunButt {
		wjBonus := float64(wepe)*2.0/3.0 + math.Min(10000.0, float64(target.MaxHP)/3.0)
		physF += wjBonus
	}
	if w.equippedWeaponKey(target) == "WJ" {
		physF *= 1.30
	}
	if wepKey == "WF" {
		spFactor := opts.WfSpFactor
		if spFactor <= 0 {
			spFactor = 1.0
		}
		if !hasSoulDrain {
			physF += float64(wepe) * cycleNorm
		}
		physF *= spFactor
	}

	// Stage 3: Physical Defense (B / A / single) vs Pierce ('n') / c4_sniper / c2_raiding / c5_higheg
	defKey := w.gd.CombatMath.DefKind[mk]
	if out.Pierced || ignoreAllDef {
		// Already pierced via c4_sniper or c5_higheg ignores mitigation
	} else if hasFlagToken(attWepFlags, "n") && w.rng.Intn(100) < 25 {
		out.Pierced = true
		out.Tags = append(out.Tags, "贯穿!")
	} else {
		switch {
		case hasFlagToken(defArmorFlags, "B") && w.rng.Intn(100) < 75:
			out.Nullified = true
			physF = 0
			out.Tags = append(out.Tags, "物抹消")
		case !ignoreHalfDef && (hasFlagToken(defArmorFlags, "A") || (defKey != "" && hasFlagToken(defArmorFlags, defKey))) && w.rng.Intn(100) < 90:
			out.DefHalved = true
			physF *= 0.5
			out.Tags = append(out.Tags, "物减半")
		}
	}

	physDmg := int(math.Round(physF))
	if !out.Nullified && physDmg < 1 {
		physDmg = 1
	}
	if opts.TrueDmg > 0 {
		physDmg += opts.TrueDmg
	}
	out.PhysicalDmg = physDmg

	// Stage 4: Elemental Damage & Attr Defense vs Attr Pierce ('y')
	exFlagsSeen := make(map[string]bool)
	var activeEx []string
	for _, ex := range w.gd.CombatMath.ExAttack {
		if hasFlagToken(attWepFlags, ex) && !exFlagsSeen[ex] {
			exFlagsSeen[ex] = true
			activeEx = append(activeEx, ex)
		}
	}
	for _, r := range opts.ExtraEx {
		ex := string(r)
		if !exFlagsSeen[ex] && w.gd.CombatMath.ExBaseDmg[ex] > 0 {
			exFlagsSeen[ex] = true
			activeEx = append(activeEx, ex)
		}
	}
	if opts.EnchantBonusEx != "" && opts.EnchantBonusEx != "d" && !exFlagsSeen[opts.EnchantBonusEx] && w.gd.CombatMath.ExBaseDmg[opts.EnchantBonusEx] > 0 {
		exFlagsSeen[opts.EnchantBonusEx] = true
		activeEx = append(activeEx, opts.EnchantBonusEx)
	}

	elemSum := 0
	var logParts []string
	logParts = append(logParts, fmt.Sprintf("物理 %d", physDmg))

	if len(activeEx) > 0 {
		if hasFlagToken(attWepFlags, "y") && w.rng.Intn(100) < 25 {
			out.ExPierced = true
			out.Tags = append(out.Tags, "属穿!")
		}

		if !out.ExPierced && !ignoreAllDef && hasFlagToken(defArmorFlags, "b") && w.rng.Intn(100) < 75 {
			elemSum = len(activeEx)
			out.Tags = append(out.Tags, "属抹消")
			logParts = append(logParts, fmt.Sprintf("属性 %d(抹消)", elemSum))
		} else {
			goodWepTarget := mk
			for _, ex := range activeEx {
				baseEx := float64(w.gd.CombatMath.ExBaseDmg[ex])
				wepDiv := w.gd.CombatMath.ExWepDmg[ex]
				skillDiv := w.gd.CombatMath.ExSkillDmg[ex]
				val := baseEx
				if wepDiv > 0 {
					val += float64(wepe) / float64(wepDiv)
				}
				if skillDiv > 0 {
					val += float64(wepSkill) / float64(skillDiv)
				}
				if gw, ok := w.gd.CombatMath.ExGoodWep[ex]; ok && gw == goodWepTarget {
					val *= 2.0
				}
				maxEx := w.gd.CombatMath.ExMaxDmg[ex]
				if maxEx > 0 && val > float64(maxEx) {
					val = float64(maxEx)
				}
				exFluc := w.gd.CombatMath.ExDmgFluc[ex]
				if exFluc > 0 {
					d := float64(w.rng.Intn(exFluc*2+1)-exFluc) / 100.0
					val *= 1.0 + d
				}
				if att != nil && att.ClubID == 3 && wepKey == "WC" {
					if ek := weaponEnchantKeyForEx(ex); ek != "" && att.EnchantStacks[ek] > 0 {
						val *= 1.0 + float64(att.EnchantStacks[ek])/100.0
					}
				}
				val *= elemMult
				infCode := w.gd.CombatMath.ExInf[ex]
				if infCode != "" && strings.Contains(target.Ailments, infCode) {
					if pMult := w.gd.CombatMath.ExInfPunish[ex]; pMult > 0 {
						val *= pMult
					}
				}
				blockedByDef := false
				exDefKey := w.gd.CombatMath.ExDefKind[ex]
				if !out.ExPierced && !ignoreAllDef && (hasFlagToken(defArmorFlags, "a") || (exDefKey != "" && hasFlagToken(defArmorFlags, exDefKey))) && w.rng.Intn(100) < 90 {
					val *= 0.5
					blockedByDef = true
				}
				ed := maxInt(1, int(math.Round(val)))
				elemSum += ed

				// Inflict permanent ailment if not blocked by attr def
				if infCode != "" && !blockedByDef {
					baseR := float64(w.gd.CombatMath.ExInfR[ex])
					skR := w.gd.CombatMath.ExSkillInfR[ex]
					maxR := float64(w.gd.CombatMath.ExMaxInfR[ex])
					if maxR <= 0 {
						maxR = 60
					}
					chance := math.Min(maxR, baseR+float64(wepSkill)*skR)
					if opts.EnchantBonusEx == ex {
						chance = math.Max(chance, 65)
					}
					if w.rng.Float64()*100.0 < chance {
						if nextAil, added := appendUniqueAilment(target.Ailments, infCode); added {
							target.Ailments = nextAil
							out.InflictedAilments = append(out.InflictedAilments, infCode)
							if aname, ok := ailmentNames[infCode]; ok {
								out.Tags = append(out.Tags, aname+"!")
							}
						}
					}
				}
			}
			logParts = append(logParts, fmt.Sprintf("属性 %d", elemSum))
		}
	}
	if att != nil && att.ClubID == 2 && wepKey == "WK" && att.BuffTimers["c2_annihil"] > 0 {
		annihilElem := maxInt(8, int(math.Round(baseAtt*0.35)))
		elemSum += annihilElem
		logParts = append(logParts, fmt.Sprintf("歼灭斩伤 %d", annihilElem))
	}
	out.ElemDmg = elemSum
	if !opts.SkipMiniBlastVFX && !out.SoulDrained && elemSum > 0 && hasFlagToken(activeEx, "d") {
		out.MiniBlastTriggered = true
	}

	// Stage 5: Final Damage, Skill Multipliers, Damage Control ('h'), c3_offset & c4_headshot
	finalF := float64(physDmg+elemSum) * finalMult
	if att != nil {
		if opts.StealthBlastBonus > 0 {
			finalF *= 1.0 + opts.StealthBlastBonus
			out.Tags = append(out.Tags, fmt.Sprintf("潜行奇袭+%.0f%%", opts.StealthBlastBonus*100))
		}
		if att.ClubID == 3 && wepKey == "WC" && att.Level >= 9 && opts.DistM >= 5.0 {
			finalF *= 1.15
			out.Tags = append(out.Tags, "枭眼+15%")
		}
		if att.ClubID == 4 && (wepKey == "WG" || wepKey == "WJ") {
			if blv := clampInt(att.SkillLevels["c4_break"], 0, 3); blv > 0 && len(target.Injuries) > 0 {
				infGain := float64(len(target.Injuries)*[]int{0, 10, 20, 30}[blv]) / 100.0
				finalF *= 1.0 + infGain
				out.Tags = append(out.Tags, fmt.Sprintf("破甲+%.0f%%", infGain*100))
			}
		}
		if att.ClubID == 2 && wepKey == "WK" && att.BuffTimers["c2_annihil"] > 0 && w.rng.Intn(100) < 20 {
			finalF *= 2.0
			out.Tags = append(out.Tags, "歼灭×2!")
		}
	}
	if !ignoreAllDef && target.ClubID == 1 && target.Level >= 18 {
		choice := target.SkillChoices["c1_veteran"]
		if choice == "" {
			choice = "WD"
		}
		if choice == pk || choice == wepKey {
			finalF *= 0.70
			out.Tags = append(out.Tags, "百战-30%")
		}
	}
	finalDmg := int(math.Round(finalF))
	if finalDmg < 1 {
		finalDmg = 1
	}

	if !ignoreAllDef && hasFlagToken(defArmorFlags, "h") && finalDmg >= 1950 && !(out.Pierced && out.ExPierced) {
		if w.rng.Intn(100) < 90 {
			finalDmg = 1950 + w.rng.Intn(100)
			out.DamageControlled = true
			target.ShieldFlashLeft = 0.65
			out.Tags = append(out.Tags, "伤害制御!")
			logParts = append(logParts, fmt.Sprintf("伤害制御->%d", finalDmg))
		}
	}

	// Club 3 c3_offset (对撞) damage block on being hit while holding WC
	if !ignoreAllDef && target.ClubID == 3 && target.Level >= 13 && target.SkillChoices["c3_offset"] != "off" && w.equippedWeaponKey(target) == "WC" {
		if twep := target.Equipment["weapon"]; twep != nil && twep.Effect > 0 {
			chancePct := math.Min(70.0, float64(target.Proficiencies["WC"])*0.1)
			if w.rng.Float64()*100.0 < chancePct {
				block := minInt(3000, int(math.Round(math.Sqrt(float64(twep.Effect))*10.0)))
				if block > 0 {
					finalDmg = maxInt(1, finalDmg-block)
					twep.Effect = maxInt(1, (twep.Effect*97)/100)
					target.ShieldFlashLeft = 0.55
					out.Tags = append(out.Tags, fmt.Sprintf("对撞抵挡-%d", block))
				}
			}
		}
	}

	// Club 4 c4_headshot (爆头)
	if att != nil && att.ClubID == 4 && (wepKey == "WG" || wepKey == "WJ") && w.isSkillActiveUnlocked(att, 4, "c4_headshot") {
		if finalDmg > int(float64(target.HP)*0.85) {
			if target.Tier == "boss" {
				extra := maxInt(1, (target.MaxHP*20)/100)
				finalDmg += extra
				out.Tags = append(out.Tags, fmt.Sprintf("爆头重创+%d!", extra))
			} else {
				finalDmg = maxInt(finalDmg, target.HP)
				out.Tags = append(out.Tags, "爆头秒杀!")
			}
		}
	}
	out.FinalDmg = finalDmg

	// Apply HP damage, Rage gain, Club 1 SP burn, Club 9 Iceheart purify
	target.HP -= finalDmg
	rageGain := 10 + minInt(25, finalDmg/40)
	if target.ClubID == 1 && target.Level >= 6 {
		rageGain += 1 + w.rng.Intn(2) // c1_burnsp extra rage on hit
	}
	target.Rage = minInt(255, target.Rage+rageGain)
	if att != nil && !att.IsBot && finalDmg > 0 {
		attRage := 2
		if hasFlagToken(attWepFlags, "c") {
			attRage += 1 + w.rng.Intn(2)
		}
		att.Rage = minInt(255, att.Rage+attRage)
		if att.ClubID == 1 && att.Level >= 6 && wepKey == "WP" {
			burn := maxInt(1, int(math.Round(float64(finalDmg)*0.33)))
			target.SP = maxInt(1, target.SP-burn)
		}
	}
	if target.Alive && target.HP > 0 && target.ClubID == 9 && target.Level >= 7 && target.IceheartCDLeft == 0 {
		if target.Injuries != "" {
			target.Injuries = target.Injuries[1:]
			target.IceheartCDLeft = 2.0
			target.Rage = minInt(255, target.Rage+40)
			out.Tags = append(out.Tags, "冰心+40怒")
		} else if target.Ailments != "" {
			target.Ailments = target.Ailments[1:]
			target.IceheartCDLeft = 2.0
			target.Rage = minInt(255, target.Rage+40)
			out.Tags = append(out.Tags, "冰心+40怒")
		}
	}
	if att != nil && att.Player != nil {
		att.Player.DamageDealt += finalDmg
	}
	if target.Player != nil {
		target.Player.DamageTaken += finalDmg
	}
	w.markCombatBossBGM(att, target)
	if target.IsBot && target.NPC != nil && att != nil && !isActorPhasedOrGhost(att) {
		target.NPC.AggroTargetID = att.ID
		target.NPC.AggroTimer = 6.0
	}

	// Stage 6: High-Damage Recoil (>= 1000) & HP Control ('H') & c9_iceheart (-80%)
	if att != nil && att.Alive && finalDmg >= 1000 && !opts.IsGunButt {
		recoil := 0
		switch {
		case finalDmg >= 5000:
			recoil = (att.HP * 4) / 5
		case finalDmg >= 2000:
			recoil = (att.HP * 2) / 3
		default:
			recoil = att.HP / 2
		}
		if recoil < 1 {
			recoil = 1
		}
		if hasFlagToken(attArmorFlags, "H") {
			recoil = maxInt(1, recoil/10)
			att.RecoilFXKind = "recoil_light"
			att.RecoilFXLeft = 0.45
			out.Tags = append(out.Tags, "HP制御")
		} else if att.ClubID == 9 && att.Level >= 7 && wepKey == "WF" {
			recoil = maxInt(1, (recoil*20)/100)
			att.RecoilFXKind = "recoil_light"
			att.RecoilFXLeft = 0.45
			out.Tags = append(out.Tags, "冰心减反")
		} else {
			att.RecoilFXKind = "recoil_heavy"
			att.RecoilFXLeft = 0.55
			out.Tags = append(out.Tags, "反噬!")
		}
		out.RecoilDmg = recoil
		att.HP = maxInt(1, att.HP-recoil)
		logParts = append(logParts, fmt.Sprintf("反噬 -%d", recoil))
	}

	// Stage 7: Armor Durability -> Part Injury ('h/b/a/f') & Melee Durability on Hit Only
	infRate := 20
	switch wepKey {
	case "WK":
		infRate = 30
	case "WP":
		infRate = 35
	case "WN":
		infRate = 18
	case "WC", "WD":
		infRate = 25
	}
	armorPasses := 1 + extraBreakPasses
	if att != nil && att.ClubID == 4 && (wepKey == "WG" || wepKey == "WJ") {
		if blv := clampInt(att.SkillLevels["c4_break"], 0, 3); blv > 0 {
			infRate += []int{0, 50, 100, 150}[blv]
			armorPasses += []int{0, 1, 2, 4}[blv]
		}
	}
	for pass := 0; pass < armorPasses; pass++ {
		if w.rng.Intn(100) < infRate {
			parts := []string{"b", "h", "a", "f"}
			part := parts[w.rng.Intn(len(parts))]
			slot := injuryPartToSlot(part)
			arm := target.Equipment[slot]
			if arm != nil && arm.Name != "" {
				if arm.Stack > 0 {
					arm.Stack--
					out.ArmorDamagedSlot = slot
					if arm.Stack == 0 {
						out.ArmorBrokenName = arm.Name
						delete(target.Equipment, slot)
						if !target.IsBot {
							w.pushLog(target.ID, "combat", fmt.Sprintf("防具「%s」在战斗中耐久耗尽损坏！", out.ArmorBrokenName))
						}
						if !strings.Contains(target.Injuries, part) {
							target.Injuries += part
							out.InflictedInjury = part
						}
					}
				} else {
					out.ArmorDamagedSlot = slot
				}
			} else if !strings.Contains(target.Injuries, part) {
				target.Injuries += part
				out.InflictedInjury = part
				if pname, ok := injuryNames[part]; ok {
					out.Tags = append(out.Tags, pname+"伤!")
				}
			}
		}
	}

	// Melee weapon durability loss strictly on HIT (never on empty swing)
	if opts.AllowMeleeWear && att != nil && (wepKey == "WK" || wepKey == "WP") && !opts.IsGunButt {
		if wep := att.Equipment["weapon"]; wep != nil && wep.Stack > 0 {
			wearRate := 40
			if wepKey == "WK" {
				wearRate = 50
			} else if wepKey == "WP" {
				wearRate = 35
			}
			if butcherWearHalf {
				wearRate = wearRate / 2
			}
			if w.rng.Intn(100) < wearRate {
				wep.Stack--
				if wep.Stack == 0 {
					brokenName := wep.Name
					out.WeaponBroken = true
					att.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
					if !att.IsBot {
						w.pushLog(att.ID, "combat", fmt.Sprintf("你的武器「%s」耐久耗尽损毁，已切换为空手状态！", brokenName))
					}
				}
			}
		}
	}

	// Stage 8: Proficiency on hit (+1), 1.5s Throttled Hit EXP & Level-Up, Floating Combat Text, Detailed $log & Corpse Drops
	if att != nil && !att.IsBot && finalDmg > 0 {
		if att.Proficiencies == nil {
			att.Proficiencies = make(map[string]int)
		}
		att.Proficiencies[pk]++

		if att.HitExpAt == nil {
			att.HitExpAt = make(map[uint64]float64)
		}
		lastExpAt, seenTarget := att.HitExpAt[target.ID]
		if !seenTarget || w.SimTimeSec-lastExpAt >= 1.5 {
			att.HitExpAt[target.ID] = w.SimTimeSec
			expUp := calcLegacyHitExp(att.Level, target.Level)
			att.Exp += expUp
			w.checkLevelUpLocked(att)
		}
	}

	srcName := opts.SourceLabel
	if srcName == "" {
		srcName = wepName
	}
	tagStr := ""
	if len(out.Tags) > 0 {
		tagStr = " [" + strings.Join(out.Tags, "·") + "]"
	}
	out.SummaryLog = fmt.Sprintf("[%s] 对 %s 造成 %d 伤害（%s）%s", srcName, target.Name, finalDmg, strings.Join(logParts, " + "), tagStr)

	if att != nil && !att.IsBot {
		w.pushLog(att.ID, "combat", out.SummaryLog)
	}
	if !target.IsBot {
		attName := "战场环境"
		if att != nil {
			attName = att.Name
		}
		w.pushLog(target.ID, "combat", fmt.Sprintf("受到 %s [%s] %d 伤害（%s）%s", attName, srcName, finalDmg, strings.Join(logParts, " + "), tagStr))
	}

	if z := w.zones[target.MapID]; z != nil {
		col := "phys"
		switch {
		case out.DamageControlled:
			col = "shield"
		case out.Pierced || out.ExPierced || finalDmg >= 500:
			col = "crit"
		case elemSum > physDmg:
			col = "elem"
		}
		z.Floats = append(z.Floats, CombatFloat{
			ID:    w.allocID(),
			X:     target.X,
			Y:     WrapCoord(target.Y-0.4, MapSize),
			Text:  fmt.Sprintf("-%d", finalDmg),
			Color: col,
			Tags:  append([]string(nil), out.Tags...),
			TTL:   1.0,
		})
		if out.MiniBlastTriggered {
			var ownerID uint64
			if att != nil {
				ownerID = att.ID
			}
			z.Slashes = append(z.Slashes, SlashFX{
				ID: w.allocID(), OwnerID: ownerID, Kind: "mini_explosion",
				Elem: "d", Color: "#f97316",
				X: target.X, Y: target.Y, RadiusM: 0.85, ArcDeg: 360, TTL: 0.28,
			})
			z.SoundPings = append(z.SoundPings, SoundPing{
				ID: w.allocID(), Kind: "explosion", X: target.X, Y: target.Y, TTL: 1.5,
			})
		}
		if out.RecoilDmg > 0 && att != nil && att.MapID == z.Meta.ID {
			z.Floats = append(z.Floats, CombatFloat{
				ID:    w.allocID(),
				X:     att.X,
				Y:     WrapCoord(att.Y-0.4, MapSize),
				Text:  fmt.Sprintf("反噬 -%d", out.RecoilDmg),
				Color: "recoil",
				TTL:   1.05,
			})
		}
	}

	w.checkDamageRecordLocked(att, target, finalDmg)

	if target.HP <= 0 {
		if target.IsBot && w.tryEvolveHeroine(target) {
			return out
		}
		target.HP = 0
		target.Alive = false
		w.spawnCorpseLocked(target)
		if att != nil {
			att.Kills++
			msg := fmt.Sprintf("【击杀播报】%s 使用 [%s] 击杀了 %s！（造成 %d 伤害）", att.Name, srcName, target.Name, finalDmg)
			if att.Player != nil && att.Player.KillMsg != "" {
				msg += fmt.Sprintf(" —— %s：「%s」", att.Name, att.Player.KillMsg)
			}
			w.broadcastGlobalLog("broadcast", msg)
			if !att.IsBot {
				if att.ClubID == 4 && att.Level >= 8 {
					gold := att.Level * 2
					att.Money += gold
					w.pushLog(att.ID, "combat", fmt.Sprintf("击败 %s！（[%s] 最终 %d 伤害，「掠夺」额外获得 +%d 金钱｜战利品与金钱已留在尸体上）", target.Name, srcName, finalDmg, gold))
				} else {
					w.pushLog(att.ID, "combat", fmt.Sprintf("击败 %s！（[%s] 最终 %d 伤害｜战利品与金钱已留在尸体上）", target.Name, srcName, finalDmg))
				}
			}
		} else {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【阵亡播报】%s 倒在了战场中。", target.Name))
		}
		if target.Player != nil && target.Player.LastWord != "" {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【临终遗言】%s：「%s」", target.Name, target.Player.LastWord))
		}
		if !target.IsBot {
			if w.Mode == "demo" {
				target.HP = target.MaxHP
				target.SP = target.MaxSP
				target.Injuries = ""
				target.Ailments = ""
				target.ShieldFlashLeft = 0
				target.X, target.Y = MapCenter, MapCenter
				target.Alive = true
				w.pushLog(target.ID, "combat", "生命归零，已在广场中心复活重置。")
			} else {
				if target.Player != nil {
					target.Player.Eliminated = true
				}
				w.pushLog(target.ID, "combat", "你在战场上阵亡了！请返回大厅查看战绩或重新登记参战。")
				w.recountPlayersLocked()
			}
		} else {
			w.recountPlayersLocked()
		}
	}

	return out
}

func (w *SimWorld) spawnCorpseLocked(target *Actor) {
	if target == nil {
		return
	}
	z := w.zones[target.MapID]
	if z == nil {
		return
	}
	cid := w.allocID()
	money := maxInt(0, target.Money)
	var drops []config.ItemSpec
	for _, slot := range []string{"weapon", "body", "head", "arm", "foot", "accessory"} {
		if eq := target.Equipment[slot]; eq != nil {
			if slot == "weapon" && eq.Kind == "WN" {
				continue
			}
			if cp := cloneValidItem(eq); cp != nil {
				drops = append(drops, *cp)
			}
		}
	}
	for i := range target.Inventory {
		if cp := cloneValidItem(&target.Inventory[i]); cp != nil {
			drops = append(drops, *cp)
		}
	}
	const CorpseTTLSec = 180.0
	if money > 0 || len(drops) > 0 {
		z.Corpses[cid] = &Corpse{
			ID:     cid,
			Name:   target.Name,
			Avatar: target.Avatar,
			X:      target.X,
			Y:      target.Y,
			TTL:    CorpseTTLSec,
			Money:  money,
			Items:  drops,
		}
	}
}

// GunAmmoRule captures the legacy PHPDTS firearm ammo classification & reload cap rules (item.func.php:386-458).
type GunAmmoRule struct {
	IsGun        bool
	CanReload    bool
	AllowedKind  string // "GB" | "GBr" | "GBi" | "GBe" | "GBh"
	AllowedLabel string
	ReloadCap    int
}

func isAmmoKind(kind string) bool {
	return strings.HasPrefix(kind, "GB")
}

func ammoKindLabel(kind string) string {
	switch kind {
	case "GBr":
		return "机枪弹药 (GBr)"
	case "GBi":
		return "气体弹药 (GBi)"
	case "GBe":
		return "能源弹药 (GBe)"
	case "GBh":
		return "重型弹药 (GBh)"
	case "GB":
		return "手枪弹药 (GB)"
	default:
		return kind
	}
}

func gunAmmoRuleForItem(wep *config.ItemSpec) GunAmmoRule {
	if wep == nil || wep.Kind == "" {
		return GunAmmoRule{}
	}
	isWJ := strings.HasPrefix(wep.Kind, "WJ")
	isWG := strings.HasPrefix(wep.Kind, "WG")
	if !isWJ && !isWG {
		return GunAmmoRule{}
	}
	_ = wep.Compile()
	if hasFlagToken(wep.Flags, "o") {
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    false,
			AllowedLabel: "不可装填(一发)",
		}
	}
	if isWJ {
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBh",
			AllowedLabel: ammoKindLabel("GBh"),
			ReloadCap:    3,
		}
	}
	switch {
	case hasFlagToken(wep.Flags, "e") || hasFlagToken(wep.Flags, "w"):
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBe",
			AllowedLabel: ammoKindLabel("GBe"),
			ReloadCap:    18,
		}
	case hasFlagToken(wep.Flags, "i") || hasFlagToken(wep.Flags, "u"):
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBi",
			AllowedLabel: ammoKindLabel("GBi"),
			ReloadCap:    18,
		}
	case hasFlagToken(wep.Flags, "r"):
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBr",
			AllowedLabel: ammoKindLabel("GBr"),
			ReloadCap:    24,
		}
	default:
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GB",
			AllowedLabel: ammoKindLabel("GB"),
			ReloadCap:    12,
		}
	}
}

// weaponAmmoCount returns live remaining shots in a firearm (Stack == -1/$nosta means 0 / empty chamber).
func weaponAmmoCount(wep *config.ItemSpec) int {
	if wep == nil {
		return 0
	}
	if !strings.HasPrefix(wep.Kind, "WG") && !strings.HasPrefix(wep.Kind, "WJ") {
		return 0
	}
	if wep.Stack <= 0 {
		return 0
	}
	return wep.Stack
}

func (w *SimWorld) syncActorGunStateLocked(a *Actor) {
	if a == nil {
		return
	}
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun {
		a.MagAmmo = 0
		a.MagMax = 0
		return
	}
	if a.IsBot {
		capVal := rule.ReloadCap
		if capVal <= 0 {
			capVal = maxInt(12, weaponAmmoCount(wep))
		}
		a.MagMax = capVal
		if a.MagAmmo <= 0 && a.ReloadLeft == 0 {
			if cur := weaponAmmoCount(wep); cur > 0 {
				a.MagAmmo = cur
			} else {
				a.MagAmmo = capVal
			}
		}
		return
	}
	cur := weaponAmmoCount(wep)
	a.MagAmmo = cur
	if rule.CanReload {
		a.MagMax = rule.ReloadCap
	} else {
		a.MagMax = cur
	}
}

func (w *SimWorld) consumeGunAmmoLocked(a *Actor, shots int) {
	if a == nil || shots <= 0 {
		return
	}
	if a.IsBot {
		a.MagAmmo = maxInt(0, a.MagAmmo-shots)
		return
	}
	wep := a.Equipment["weapon"]
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun {
		return
	}
	cur := weaponAmmoCount(wep)
	next := cur - shots
	if next <= 0 {
		wep.Stack = -1 // legacy $weps = $nosta when ammo runs dry
		a.MagAmmo = 0
		a.PendingBurstHits = 0
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」弹药用光了！", wep.Name))
		return
	}
	wep.Stack = next
	a.MagAmmo = next
}

func (w *SimWorld) gunButtWearLocked(a *Actor) {
	if a == nil || a.IsBot || a.Equipment == nil {
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "WN" || wep.Effect <= 0 {
		return
	}
	// Legacy revattr.func.php:532 + itemmain.func.php:1805: gun-butt strikes wear down weapon effect over repeated use.
	if w.rng.Intn(4) == 0 {
		wep.Effect = maxInt(0, wep.Effect-1)
		if wep.Effect <= 0 {
			oldName := wep.Name
			a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
			w.resetWeaponRuntimeLocked(a, "WN")
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」用枪托过度砸击已损毁，切换为空手状态！", oldName))
		} else {
			w.pushLog(a.ID, "combat", fmt.Sprintf("使用「%s」枪托近战，武器效果下降 1（当前效 %d）。", wep.Name, wep.Effect))
		}
	}
}

func (w *SimWorld) findCompatibleAmmoSlot(a *Actor, wep *config.ItemSpec) int {
	if a == nil {
		return -1
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun || !rule.CanReload || rule.AllowedKind == "" {
		return -1
	}
	for i, it := range a.Inventory {
		if it.Name != "" && it.Kind == rule.AllowedKind && it.Stack != 0 {
			return i
		}
	}
	return -1
}

func (w *SimWorld) hasAnyAmmoInBag(a *Actor) bool {
	if a == nil {
		return false
	}
	for _, it := range a.Inventory {
		if it.Name != "" && isAmmoKind(it.Kind) && it.Stack != 0 {
			return true
		}
	}
	return false
}

func (w *SimWorld) startReloadLocked(a *Actor, bagIdx int) bool {
	if a == nil || !a.Alive {
		return false
	}
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun {
		return false
	}
	w.syncActorGunStateLocked(a)
	if !rule.CanReload {
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」带有【一发】属性，不能装填弹药。", wep.Name))
		}
		return false
	}
	if a.ReloadLeft > 0 {
		return false
	}
	if a.MagAmmo >= rule.ReloadCap {
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」当前弹药已满 (%d/%d)，不能再装弹。", wep.Name, a.MagAmmo, rule.ReloadCap))
		}
		return false
	}
	chosen := bagIdx
	if chosen >= 0 {
		if chosen >= len(a.Inventory) || a.Inventory[chosen].Name == "" {
			return false
		}
		picked := a.Inventory[chosen]
		if !isAmmoKind(picked.Kind) {
			return false
		}
		if picked.Kind != rule.AllowedKind {
			if !a.IsBot {
				w.pushLog(a.ID, "combat", fmt.Sprintf("枪械类型和弹药类型不匹配：「%s」需要 %s，不能装填「%s」(%s)。", wep.Name, rule.AllowedLabel, picked.Name, picked.Kind))
			}
			return false
		}
	} else if !a.IsBot {
		chosen = w.findCompatibleAmmoSlot(a, wep)
		if chosen < 0 {
			if w.hasAnyAmmoInBag(a) {
				w.pushLog(a.ID, "combat", fmt.Sprintf("背包内已有弹药与「%s」不匹配（需要 %s；空仓时左键将挥动枪托近战）！", wep.Name, rule.AllowedLabel))
			} else {
				w.pushLog(a.ID, "combat", fmt.Sprintf("背包内没有可用的 %s（空仓时左键将挥动枪托近战）！", rule.AllowedLabel))
			}
			return false
		}
	}
	wepKey := w.equippedWeaponKey(a)
	prof := w.gd.Weapons.Profiles[wepKey]
	reloadSec := prof.ReloadSec
	if reloadSec <= 0 {
		if wepKey == "WJ" {
			reloadSec = 2.2
		} else {
			reloadSec = 1.8
		}
	}
	if a.ClubID == 4 {
		if lv := clampInt(a.SkillLevels["c4_stable"], 0, 6); lv > 0 {
			reloadSec *= 1.0 - 0.25*(float64(lv)/6.0)
		}
	}
	a.ReloadAmmoSlot = chosen
	a.ReloadLeft = reloadSec
	if !a.IsBot {
		w.pushLog(a.ID, "combat", fmt.Sprintf("为「%s」装填 %s 中 (%.1fs｜移速 -30%%)...", wep.Name, rule.AllowedLabel, reloadSec))
	}
	return true
}

func (w *SimWorld) completeReloadLocked(a *Actor) {
	if a == nil {
		return
	}
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun || !rule.CanReload {
		a.ReloadAmmoSlot = -1
		return
	}
	if a.IsBot {
		capVal := rule.ReloadCap
		if capVal <= 0 {
			capVal = 12
		}
		a.MagMax = capVal
		a.MagAmmo = capVal
		a.ReloadAmmoSlot = -1
		return
	}
	cur := weaponAmmoCount(wep)
	need := rule.ReloadCap - cur
	if need <= 0 {
		a.ReloadAmmoSlot = -1
		w.syncActorGunStateLocked(a)
		return
	}
	loaded := 0
	// Try preferred slot first, then fall back to any matching ammo slot of exact AllowedKind
	trySlot := func(idx int) {
		if need <= 0 || idx < 0 || idx >= len(a.Inventory) {
			return
		}
		it := &a.Inventory[idx]
		if it.Name == "" || it.Kind != rule.AllowedKind {
			return
		}
		if it.Stack < 0 {
			loaded += need
			need = 0
			return
		}
		take := minInt(need, it.Stack)
		loaded += take
		need -= take
		it.Stack -= take
		if it.Stack <= 0 {
			w.clearBagSlotLocked(a, idx+2)
		}
	}
	if a.ReloadAmmoSlot >= 0 {
		trySlot(a.ReloadAmmoSlot)
	}
	for need > 0 {
		nextIdx := w.findCompatibleAmmoSlot(a, wep)
		if nextIdx < 0 {
			break
		}
		trySlot(nextIdx)
	}
	a.ReloadAmmoSlot = -1
	if loaded > 0 {
		wep.Stack = cur + loaded
		w.syncActorGunStateLocked(a)
		w.pushLog(a.ID, "combat", fmt.Sprintf("为「%s」装填完成：装入 %d 发 %s，当前残弹 %d/%d。", wep.Name, loaded, rule.AllowedLabel, wep.Stack, rule.ReloadCap))
	} else {
		w.syncActorGunStateLocked(a)
		w.pushLog(a.ID, "combat", fmt.Sprintf("换弹结束，但背包内缺少可用的 %s。", rule.AllowedLabel))
	}
}

func (w *SimWorld) consumeWeaponStackOnAttackLocked(a *Actor) {
	if a == nil || a.IsBot {
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Stack < 0 {
		return
	}
	wep.Stack--
	if wep.Stack <= 0 {
		oldName := wep.Name
		a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
		w.pushLog(a.ID, "combat", fmt.Sprintf("武器「%s」消耗殆尽，已切换为空手状态！", oldName))
	}
}

func toCombatFloatViews(floats []CombatFloat) []protocol.CombatFloatView {
	if len(floats) == 0 {
		return nil
	}
	out := make([]protocol.CombatFloatView, 0, len(floats))
	for _, f := range floats {
		out = append(out, protocol.CombatFloatView{
			ID:    f.ID,
			X:     f.X,
			Y:     f.Y,
			Text:  f.Text,
			Color: f.Color,
			Tags:  append([]string(nil), f.Tags...),
			TTL:   f.TTL,
		})
	}
	return out
}
