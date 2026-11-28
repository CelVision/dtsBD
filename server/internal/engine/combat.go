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
	WeaponKey      string  // Override weapon kind prefix (e.g. "WK", "WP", "WG", "WJ", "WC", "WD", "WF", "WN")
	IsGunButt      bool    // True when empty WG/WJ uses emergency gun-butt melee (WP, wepe/5)
	DmgMult        float64 // Skill / combo / burst multiplier (default 1.0)
	TrueDmg        int     // Flat bonus true damage after physical mitigation
	WfSpFactor     float64 // For WF: 0.5..1.0 based on SP spent (default 1.0 when <= 0 and not WF, or 0.5)
	ExtraEx        string  // Extra elemental flags (e.g. "u" for WD blast, "i" for WF wave)
	SourceLabel    string  // Display action label in logs
	AllowMeleeWear bool    // True for WK/WP hits (never true for empty whiffs)
	SkipMultiHit   bool    // True for follow-up burst strikes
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
	ArmorBrokenName   string
	WeaponBroken      bool
	Tags              []string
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
		wepeT = maxInt(1, wepe/5)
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
	raw := target.BaseDef + equipDef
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
	if target == nil || !target.Alive || isTeleportInvuln(target) || areTeammates(att, target) {
		out.Skipped = true
		return out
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
		wepKey = "WP"
		mk = "P"
		pk = "WP"
		wepName += "(枪托)"
	}

	// Stage 1: Collect flags & apply Three Drains (+ / * / -)
	var attWepFlags, attArmorFlags []string
	if att != nil {
		attWepFlags = collectFlagsFromSlots(att.Equipment, []string{"weapon", "accessory"})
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

	skillDmg := w.gd.CombatMath.SkillDmg[mk]
	if skillDmg <= 0 {
		skillDmg = 0.6
	}
	cycleNorm := w.weaponCycleNorm(wepKey)
	flucPct := w.gd.CombatMath.DmgFluc[mk]
	flucFactor := 1.0
	if flucPct > 0 {
		delta := float64(w.rng.Intn(flucPct*2+1)-flucPct) / 100.0
		flucFactor = 1.0 + delta
	}
	rollVariance := 0.85 + w.rng.Float64()*0.15

	physF := (baseAtt / baseDef) * float64(wepSkill) * skillDmg * cycleNorm * flucFactor * rollVariance * opts.DmgMult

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
		physF *= 1.5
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

	// Stage 3: Physical Defense (B / A / single) vs Pierce ('n')
	defKey := w.gd.CombatMath.DefKind[mk]
	if hasFlagToken(attWepFlags, "n") && w.rng.Intn(100) < 25 {
		out.Pierced = true
		out.Tags = append(out.Tags, "贯穿!")
	} else {
		switch {
		case hasFlagToken(defArmorFlags, "B") && w.rng.Intn(100) < 75:
			out.Nullified = true
			physF = 0
			out.Tags = append(out.Tags, "物抹消")
		case (hasFlagToken(defArmorFlags, "A") || (defKey != "" && hasFlagToken(defArmorFlags, defKey))) && w.rng.Intn(100) < 90:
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

	elemSum := 0
	var logParts []string
	logParts = append(logParts, fmt.Sprintf("物理 %d", physDmg))

	if len(activeEx) > 0 {
		if hasFlagToken(attWepFlags, "y") && w.rng.Intn(100) < 25 {
			out.ExPierced = true
			out.Tags = append(out.Tags, "属穿!")
		}

		if !out.ExPierced && hasFlagToken(defArmorFlags, "b") && w.rng.Intn(100) < 75 {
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
				infCode := w.gd.CombatMath.ExInf[ex]
				if infCode != "" && strings.Contains(target.Ailments, infCode) {
					if pMult := w.gd.CombatMath.ExInfPunish[ex]; pMult > 0 {
						val *= pMult
					}
				}
				blockedByDef := false
				exDefKey := w.gd.CombatMath.ExDefKind[ex]
				if !out.ExPierced && (hasFlagToken(defArmorFlags, "a") || (exDefKey != "" && hasFlagToken(defArmorFlags, exDefKey))) && w.rng.Intn(100) < 90 {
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
	out.ElemDmg = elemSum

	// Stage 5: Final Damage + Damage Control ('h')
	finalDmg := physDmg + elemSum
	if finalDmg < 1 {
		finalDmg = 1
	}

	if hasFlagToken(defArmorFlags, "h") && finalDmg >= 1950 && !(out.Pierced && out.ExPierced) {
		if w.rng.Intn(100) < 90 {
			finalDmg = 1950 + w.rng.Intn(100)
			out.DamageControlled = true
			target.ShieldFlashLeft = 0.65
			out.Tags = append(out.Tags, "伤害制御!")
			logParts = append(logParts, fmt.Sprintf("伤害制御->%d", finalDmg))
		}
	}
	out.FinalDmg = finalDmg

	// Apply HP damage
	target.HP -= finalDmg
	rageGain := 10 + minInt(25, finalDmg/40)
	target.Rage = minInt(255, target.Rage+rageGain)
	if att != nil && att.Player != nil {
		att.Player.DamageDealt += finalDmg
	}
	if target.Player != nil {
		target.Player.DamageTaken += finalDmg
	}
	if target.IsBot && target.NPC != nil && att != nil {
		target.NPC.AggroTargetID = att.ID
		target.NPC.AggroTimer = 6.0
	}

	// Stage 6: High-Damage Recoil (>= 1000) & HP Control ('H')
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
				// Infinite durability armor absorbs the injury roll cleanly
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

	// Melee weapon durability loss strictly on HIT (never on empty swing)
	if opts.AllowMeleeWear && att != nil && (wepKey == "WK" || wepKey == "WP") && !opts.IsGunButt {
		if wep := att.Equipment["weapon"]; wep != nil && wep.Stack > 0 {
			wearRate := 40
			if wepKey == "WK" {
				wearRate = 50
			} else if wepKey == "WP" {
				wearRate = 35
			}
			if w.rng.Intn(100) < wearRate {
				wep.Stack--
				if wep.Stack == 0 {
					brokenName := wep.Name
					out.WeaponBroken = true
					att.Equipment["weapon"] = &config.ItemSpec{Name: "空手", Kind: "WN", Effect: 0, Stack: -1}
					if !att.IsBot {
						w.pushLog(att.ID, "combat", fmt.Sprintf("你的武器「%s」耐久耗尽损毁，已切换为空手 (WN)！", brokenName))
					}
				}
			}
		}
	}

	// Stage 8: Proficiency on hit (+1 matching held weapon category), Floating Combat Text, Detailed $log & Kill EXP / Full Corpse Drops
	if att != nil && !att.IsBot && finalDmg > 0 {
		if att.Proficiencies == nil {
			att.Proficiencies = make(map[string]int)
		}
		att.Proficiencies[pk]++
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
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【击杀播报】%s 使用 [%s] 击杀了 %s！（造成 %d 伤害）", att.Name, srcName, target.Name, finalDmg))
			if !att.IsBot {
				expUp := calcLegacyKillExp(att.Level, target.Level)
				att.Exp += expUp
				w.pushLog(att.ID, "combat", fmt.Sprintf("击败 %s！（[%s] 最终 %d 伤害，获得 +%d 经验｜战利品与金钱已留在尸体上）", target.Name, srcName, finalDmg, expUp))
				w.checkLevelUpLocked(att)
			}
		} else {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【阵亡播报】%s 倒在了战场中。", target.Name))
		}
		if !target.IsBot {
			target.HP = target.MaxHP
			target.SP = target.MaxSP
			target.Injuries = ""
			target.Ailments = ""
			target.ShieldFlashLeft = 0
			target.X, target.Y = 30, 30
			target.Alive = true
			w.pushLog(target.ID, "combat", "生命归零，已在广场中心复活重置。")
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
	if money > 0 || len(drops) > 0 {
		z.Corpses[cid] = &Corpse{
			ID:     cid,
			Name:   target.Name,
			Avatar: target.Avatar,
			X:      target.X,
			Y:      target.Y,
			TTL:    45.0,
			Money:  money,
			Items:  drops,
		}
	}
}

func isAmmoKind(kind string) bool {
	return strings.HasPrefix(kind, "GB")
}

func isAmmoCompatible(ammoKind, wepKey string) bool {
	if !isAmmoKind(ammoKind) {
		return false
	}
	return wepKey == "WG" || wepKey == "WJ"
}

func (w *SimWorld) findCompatibleAmmoSlot(a *Actor, wepKey string) int {
	if a == nil {
		return -1
	}
	fallback := -1
	for i, it := range a.Inventory {
		if it.Name == "" || !isAmmoCompatible(it.Kind, wepKey) || it.Stack == 0 {
			continue
		}
		if wepKey == "WJ" && it.Kind == "GBh" {
			return i
		}
		if wepKey == "WG" && (it.Kind == "GB" || it.Kind == "GBr") {
			return i
		}
		if fallback < 0 {
			fallback = i
		}
	}
	return fallback
}

func (w *SimWorld) startReloadLocked(a *Actor, bagIdx int) bool {
	if a == nil || !a.Alive {
		return false
	}
	wepKey := w.equippedWeaponKey(a)
	if wepKey != "WG" && wepKey != "WJ" {
		return false
	}
	if a.ReloadLeft > 0 || a.MagAmmo >= a.MagMax {
		return false
	}
	chosen := bagIdx
	if chosen >= 0 {
		if chosen >= len(a.Inventory) || a.Inventory[chosen].Name == "" || !isAmmoCompatible(a.Inventory[chosen].Kind, wepKey) {
			return false
		}
	} else if !a.IsBot {
		chosen = w.findCompatibleAmmoSlot(a, wepKey)
		if chosen < 0 {
			w.pushLog(a.ID, "combat", "背包内没有可用弹药（弹匣空时左键攻击将挥动枪托近战）！")
			return false
		}
	}
	prof := w.gd.Weapons.Profiles[wepKey]
	reloadSec := prof.ReloadSec
	if reloadSec <= 0 {
		reloadSec = 1.8
	}
	a.ReloadAmmoSlot = chosen
	a.ReloadLeft = reloadSec
	if !a.IsBot {
		w.pushLog(a.ID, "combat", fmt.Sprintf("装填弹药中 (%.1fs｜移速 -30%%)...", reloadSec))
	}
	return true
}

func (w *SimWorld) completeReloadLocked(a *Actor) {
	if a == nil {
		return
	}
	wepKey := w.equippedWeaponKey(a)
	if a.IsBot {
		a.MagAmmo = a.MagMax
		a.ReloadAmmoSlot = -1
		return
	}
	need := a.MagMax - a.MagAmmo
	if need <= 0 {
		a.ReloadAmmoSlot = -1
		return
	}
	loaded := 0
	// Try preferred slot first, then fall back to any compatible ammo slot in bag
	trySlot := func(idx int) {
		if need <= 0 || idx < 0 || idx >= len(a.Inventory) {
			return
		}
		it := &a.Inventory[idx]
		if it.Name == "" || !isAmmoCompatible(it.Kind, wepKey) {
			return
		}
		if it.Stack < 0 {
			loaded += need
			a.MagAmmo += need
			need = 0
			return
		}
		take := minInt(need, it.Stack)
		loaded += take
		a.MagAmmo += take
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
		nextIdx := w.findCompatibleAmmoSlot(a, wepKey)
		if nextIdx < 0 {
			break
		}
		trySlot(nextIdx)
	}
	a.ReloadAmmoSlot = -1
	if loaded > 0 {
		w.pushLog(a.ID, "combat", fmt.Sprintf("换弹完成：装入 %d 发弹药（%d/%d）。", loaded, a.MagAmmo, a.MagMax))
	} else {
		w.pushLog(a.ID, "combat", "换弹结束，但背包内弹药不足。")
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
		a.Equipment["weapon"] = &config.ItemSpec{Name: "空手", Kind: "WN", Effect: 0, Stack: -1}
		w.pushLog(a.ID, "combat", fmt.Sprintf("武器「%s」消耗殆尽，已切换为空手 (WN)！", oldName))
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
