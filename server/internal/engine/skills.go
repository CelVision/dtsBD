package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

func applyClubStarterProficiency(a *Actor) {
	if a == nil {
		return
	}
	if a.Proficiencies == nil {
		a.Proficiencies = make(map[string]int)
	}
	switch a.ClubID {
	case 1:
		a.Proficiencies["WP"] += 50
	case 2:
		a.Proficiencies["WK"] += 50
	case 3:
		a.Proficiencies["WC"] += 50
	case 4:
		a.Proficiencies["WG"] += 50
	case 5:
		a.Proficiencies["WD"] += 50
	case 9:
		a.Proficiencies["WF"] += 40
	}
}

func initActorSkillDefaults(a *Actor) {
	if a == nil {
		return
	}
	if a.SkillLevels == nil {
		a.SkillLevels = make(map[string]int)
	}
	if a.SkillPointsSpent == nil {
		a.SkillPointsSpent = make(map[string]int)
	}
	if a.SkillCDs == nil {
		a.SkillCDs = make(map[string]float64)
	}
	if a.SkillUses == nil {
		a.SkillUses = make(map[string]int)
	}
	if a.SkillChoices == nil {
		a.SkillChoices = make(map[string]string)
	}
	if a.EnchantStacks == nil {
		a.EnchantStacks = make(map[string]int)
	}
	if a.BuffTimers == nil {
		a.BuffTimers = make(map[string]float64)
	}
	if a.HitExpAt == nil {
		a.HitExpAt = make(map[uint64]float64)
	}
	switch a.ClubID {
	case 1:
		if a.SkillChoices["c1_veteran"] == "" {
			a.SkillChoices["c1_veteran"] = "WD"
		}
	case 3:
		if a.SkillChoices["c3_offset"] == "" {
			a.SkillChoices["c3_offset"] = "on"
		}
	case 5:
		if a.SkillChoices["c5_focus"] == "" {
			a.SkillChoices["c5_focus"] = "0"
		}
	}
}

func (w *SimWorld) clubSkillSpec(clubID int, skillID string) *config.ClubTreeSkill {
	if w.gd == nil || w.gd.ClubSkillsByID == nil {
		return nil
	}
	if m := w.gd.ClubSkillsByID[clubID]; m != nil {
		return m[skillID]
	}
	return nil
}

func (w *SimWorld) isSkillUnlockedLocked(a *Actor, sk *config.ClubTreeSkill) (bool, string) {
	if a == nil || sk == nil {
		return false, "无效技能"
	}
	if sk.UnlockLevel > 0 && a.Level < sk.UnlockLevel {
		return false, fmt.Sprintf("需达到 Lv.%d 才可使用「%s」", sk.UnlockLevel, sk.Name)
	}
	if sk.MutexWith != "" {
		if a.SkillChoices["lock_"+sk.MutexWith] == "1" {
			return false, fmt.Sprintf("已选择互斥路线，无法再使用「%s」", sk.Name)
		}
		if a.SkillChoices["lock_"+sk.ID] != "1" {
			return false, fmt.Sprintf("需先在技能页确认选择解锁「%s」", sk.Name)
		}
	}
	switch sk.ID {
	case "c3_numerous":
		ok := false
		for _, v := range a.EnchantStacks {
			if v >= 60 {
				ok = true
				break
			}
		}
		if !ok {
			return false, "需「附魔」中任一属性加成达到 60% 才可生效"
		}
	case "c4_headshot":
		spent := a.SkillPointsSpent["c4_stable"] + a.SkillPointsSpent["c4_break"]
		if spent < 15 {
			return false, fmt.Sprintf("需在「静息」和「破甲」累计花费至少 15 技能点（当前 %d/15）", spent)
		}
	}
	return true, ""
}

func (w *SimWorld) isSkillActiveUnlocked(a *Actor, clubID int, skillID string) bool {
	if a == nil || a.ClubID != clubID {
		return false
	}
	sk := w.clubSkillSpec(clubID, skillID)
	if sk == nil {
		return false
	}
	if sk.UnlockLevel > 0 && a.Level < sk.UnlockLevel {
		return false
	}
	if sk.ID == "c3_numerous" || sk.ID == "c4_headshot" {
		ok, _ := w.isSkillUnlockedLocked(a, sk)
		return ok
	}
	return true
}

// UpgradeSkill spends skill points on universal legacy skills (s_hp/s_ad/f_heal),
// upgrades club skill-tree passives by variable cost tables, or locks a mutex route (c4_roar/c4_sniper).
func (w *SimWorld) UpgradeSkill(id uint64, skillID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	initActorSkillDefaults(a)

	switch skillID {
	case "s_hp":
		if a.SkillPoints <= 0 {
			w.pushLog(id, "system", "技能点不足。")
			return
		}
		a.SkillPoints--
		a.SkillLevels[skillID]++
		a.MaxHP += 3
		a.HP = minInt(a.MaxHP, a.HP+3)
		w.pushLog(id, "system", fmt.Sprintf("消耗 1 点技能点，生命上限 +3（当前 Lv.%d，MaxHP %d）。", a.SkillLevels[skillID], a.MaxHP))
		return
	case "s_ad":
		if a.SkillPoints <= 0 {
			w.pushLog(id, "system", "技能点不足。")
			return
		}
		a.SkillPoints--
		a.SkillLevels[skillID]++
		a.BaseAtt += 4
		a.BaseDef += 6
		w.pushLog(id, "system", fmt.Sprintf("消耗 1 点技能点，基础攻击 +4、基础防御 +6（当前 Lv.%d）。", a.SkillLevels[skillID]))
		return
	case "f_heal":
		if a.SkillPoints <= 0 {
			w.pushLog(id, "system", "技能点不足。")
			return
		}
		if a.HP >= a.MaxHP && a.SP >= a.MaxSP && a.Injuries == "" && a.Ailments == "" {
			w.pushLog(id, "system", "当前状态完好，不需要发动「自愈」。")
			return
		}
		a.SkillPoints--
		a.SkillLevels[skillID]++
		a.HP = a.MaxHP
		a.SP = a.MaxSP
		a.Injuries = ""
		a.Ailments = ""
		w.pushLog(id, "system", "消耗 1 点技能点发动「自愈」，生命与体力全满并清除所有伤势与异常状态！")
		return
	}

	// Club skill tree upgrades or mutually exclusive branch choice
	if sk := w.clubSkillSpec(a.ClubID, skillID); sk != nil {
		if sk.MutexWith != "" {
			if a.SkillChoices["lock_"+sk.MutexWith] == "1" {
				w.pushLog(id, "system", fmt.Sprintf("已解锁互斥技能，无法再选择「%s」。", sk.Name))
				return
			}
			if a.SkillChoices["lock_"+sk.ID] == "1" {
				w.pushLog(id, "system", fmt.Sprintf("「%s」已锁定解锁。", sk.Name))
				return
			}
			a.SkillChoices["lock_"+sk.ID] = "1"
			w.pushLog(id, "system", fmt.Sprintf("已选择路线并解锁「%s」（互斥技能已禁用），15 级起可在战斗中按 %s 释放！", sk.Name, sk.SlotKey))
			return
		}
		if sk.MaxLevel <= 0 || len(sk.Costs) == 0 {
			w.pushLog(id, "system", fmt.Sprintf("技能「%s」无需加点升级。", sk.Name))
			return
		}
		curLv := a.SkillLevels[skillID]
		if curLv >= sk.MaxLevel || curLv >= len(sk.Costs) {
			w.pushLog(id, "system", fmt.Sprintf("技能「%s」已达最高等级 Lv.%d。", sk.Name, sk.MaxLevel))
			return
		}
		cost := sk.Costs[curLv]
		if cost < 0 || a.SkillPoints < cost {
			w.pushLog(id, "system", fmt.Sprintf("升级「%s Lv.%d」需要 %d 点技能点（当前拥有 %d 点）。", sk.Name, curLv+1, cost, a.SkillPoints))
			return
		}
		a.SkillPoints -= cost
		a.SkillLevels[skillID] = curLv + 1
		a.SkillPointsSpent[skillID] += cost
		if skillID == "wd_multi_mine" {
			w.pushLog(id, "system", fmt.Sprintf("升级「%s」至 Lv.%d（消耗 %d 点），最大同时部署爆炸物提升至 %d 枚！",
				sk.Name, a.SkillLevels[skillID], cost, w.maxDeployedMines(a)))
		} else {
			w.pushLog(id, "system", fmt.Sprintf("技能「%s」升级至 Lv.%d/%d（消耗 %d 点技能点）！",
				sk.Name, a.SkillLevels[skillID], sk.MaxLevel, cost))
		}
		return
	}

	// Fallback compatibility for legacy 2D starter mobility/active slots
	club := w.gd.ClubsByID[a.ClubID]
	if club == nil {
		return
	}
	if skillID != club.Mobility.ID && skillID != club.Passive.ID && skillID != club.Active.ID {
		w.pushLog(id, "system", fmt.Sprintf("技能 %s 不属于当前社团。", skillID))
		return
	}
	if a.SkillPoints <= 0 {
		w.pushLog(id, "system", "技能点不足。")
		return
	}
	if a.SkillLevels[skillID] >= 5 {
		w.pushLog(id, "system", "该社团技能已满级。")
		return
	}
	a.SkillPoints--
	a.SkillLevels[skillID]++
	if skillID == club.Mobility.ID {
		a.BaseAtt += 4
	} else {
		a.BaseAtt += 6
	}
	w.pushLog(id, "system", fmt.Sprintf("社团基础技「%s」提升至 Lv.%d！", skillID, a.SkillLevels[skillID]))
}

// UseSkill executes a club skill button press: Z/X/C battle-arm or active buff, or toggle/choice switch.
func (w *SimWorld) UseSkill(id uint64, skillID, choice string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if a.PhaseLeft > 0 || a.PhaseWindup > 0 || (a.TeleportActive && a.TeleportLeft <= 1.0) {
		w.pushLog(id, "system", "虚化或传送无敌状态下无法使用战斗技能。")
		return
	}
	initActorSkillDefaults(a)
	sk := w.clubSkillSpec(a.ClubID, skillID)
	if sk == nil {
		return
	}

	switch sk.Kind {
	case "switch":
		unlocked, reason := w.isSkillUnlockedLocked(a, sk)
		if !unlocked {
			w.pushLog(id, "system", reason)
			return
		}
		choices := sk.SwitchChoices
		if len(choices) == 0 {
			return
		}
		next := choice
		if next == "" {
			cur := a.SkillChoices[sk.ID]
			idx := 0
			for i, c := range choices {
				if c == cur {
					idx = (i + 1) % len(choices)
					break
				}
			}
			next = choices[idx]
		} else {
			found := false
			for _, c := range choices {
				if c == next {
					found = true
					break
				}
			}
			if !found {
				return
			}
		}
		a.SkillChoices[sk.ID] = next
		switch sk.ID {
		case "c1_veteran":
			w.pushLog(id, "system", fmt.Sprintf("切换「百战」专精防御武器系为：【%s】（受到该系武器伤害 -30%%）。", WeaponKeyLabel(next)))
		case "c3_offset":
			stateLabel := "开启"
			if next == "off" {
				stateLabel = "关闭"
			}
			w.pushLog(id, "system", fmt.Sprintf("已%s「对撞」自动受击格挡。", stateLabel))
		case "c5_focus":
			modeDesc := "中立（无额外修正）"
			if next == "1" {
				modeDesc = "索敌模式（视野与雷达感应 +1.8m）"
			} else if next == "2" {
				modeDesc = "探物模式（宝箱/地上物感应 +3.0m，降低敌怪仇恨）"
			}
			w.pushLog(id, "system", fmt.Sprintf("「专注」已切换至：%s。", modeDesc))
		}
		return

	case "active":
		unlocked, reason := w.isSkillUnlockedLocked(a, sk)
		if !unlocked {
			w.pushLog(id, "system", reason)
			return
		}
		if a.SkillCDs[sk.ID] > 0 {
			w.pushLog(id, "system", fmt.Sprintf("「%s」冷却中（剩余 %.1fs）。", sk.Name, a.SkillCDs[sk.ID]))
			return
		}
		switch sk.ID {
		case "c2_annihil":
			if !w.isClubWeaponMatched(a) {
				w.pushLog(id, "system", "请手持斩系（锐器）武器后再发动「歼灭」！")
				return
			}
			a.BuffTimers["c2_annihil"] = 25.0
			a.SkillCDs["c2_annihil"] = sk.CooldownSec
			w.pushLog(id, "combat", "主动技能「歼灭」发动！25 秒内斩系攻击 20% 概率造成 200% 终伤并附带基础攻击属性斩伤。")
		case "c9_charge":
			if a.Rage >= 255 {
				w.pushLog(id, "system", "当前怒气已满（255），无需发动「充能」。")
				return
			}
			a.Rage = minInt(255, a.Rage+100)
			a.SkillUses["c9_charge"]++
			uses := a.SkillUses["c9_charge"]
			if uses > 2 {
				cd := sk.CooldownSec
				if cd <= 0 {
					cd = 75.0
				}
				a.SkillCDs["c9_charge"] = cd
				w.pushLog(id, "combat", fmt.Sprintf("技能「充能」发动（第 %d 次），怒气 +100（当前 %d）！进入 %.0fs 冷却。", uses, a.Rage, cd))
			} else {
				w.pushLog(id, "combat", fmt.Sprintf("技能「充能」发动（第 %d/2 次免费无冷却），怒气 +100（当前 %d）！", uses, a.Rage))
			}
		}
		return

	case "battle":
		unlocked, reason := w.isSkillUnlockedLocked(a, sk)
		if !unlocked {
			w.pushLog(id, "system", reason)
			return
		}
		if a.ClubID == 4 {
			wk := w.equippedWeaponKey(a)
			var wep *config.ItemSpec
			if a.Equipment != nil {
				wep = a.Equipment["weapon"]
			}
			w.syncActorGunStateLocked(a)
			rule := gunAmmoRuleForItem(wep)
			if (wk != "WG" && wk != "WJ") || (a.MagAmmo <= 0 && (!rule.CanReload || w.findCompatibleAmmoSlot(a, wep) < 0)) {
				w.pushLog(id, "system", fmt.Sprintf("发动「%s」需要持有射系/重枪武器且有可用弹药！", sk.Name))
				return
			}
		} else if !w.isClubWeaponMatched(a) {
			club := w.gd.ClubsByID[a.ClubID]
			cname := ""
			pkey := ""
			if club != nil {
				cname = club.Name
				pkey = club.PrimaryWeaponKey
			}
			w.pushLog(id, "system", fmt.Sprintf("需持「%s」匹配武器（%s）才可预备「%s」！", cname, WeaponKeyLabel(pkey), sk.Name))
			return
		}
		if a.ArmedSkillID == sk.ID {
			w.pushLog(id, "system", fmt.Sprintf("「%s」已处于预备就绪状态，下次攻击将自动触发！", sk.Name))
			return
		}
		if sk.MaxUses > 0 && a.SkillUses[sk.ID] >= sk.MaxUses {
			w.pushLog(id, "system", fmt.Sprintf("「%s」本局次数已耗尽（%d/%d）。", sk.Name, a.SkillUses[sk.ID], sk.MaxUses))
			return
		}
		if a.ArmedSkillID != "" {
			if prev := w.clubSkillSpec(a.ClubID, a.ArmedSkillID); prev != nil {
				if prev.RageCost > 0 {
					a.Rage = minInt(255, a.Rage+prev.RageCost)
				}
				if prev.MaxUses > 0 && a.SkillUses[prev.ID] > 0 {
					a.SkillUses[prev.ID]--
				}
			}
		}
		if sk.RageCost > 0 && a.Rage < sk.RageCost {
			w.pushLog(id, "system", fmt.Sprintf("怒气不足！「%s」需要 %d 怒气（当前 %d）。", sk.Name, sk.RageCost, a.Rage))
			return
		}
		if sk.RageCost > 0 {
			a.Rage -= sk.RageCost
		}
		if sk.MaxUses > 0 {
			a.SkillUses[sk.ID]++
		}
		a.ArmedSkillID = sk.ID

		// Club 5 special: if player already has armed mines and presses 高能/双响, optionally notify
		if a.ClubID == 5 {
			w.pushLog(id, "combat", fmt.Sprintf("已耗能预备「%s」：下次部署或按 E 引爆将附带高能/连爆强化！", sk.Name))
		} else {
			w.pushLog(id, "combat", fmt.Sprintf("已预备「%s」（消耗 %d 怒气）：下一次攻击将触发对应强化效果！", sk.Name, sk.RageCost))
		}
	}
}

// consumeArmedSkillLocked pops and returns the currently pre-armed battle skill ID if it matches one of allowedPrefixes/club.
func (w *SimWorld) consumeArmedSkillLocked(a *Actor) string {
	if a == nil || a.ArmedSkillID == "" {
		return ""
	}
	id := a.ArmedSkillID
	a.ArmedSkillID = ""
	return id
}

func refundWeaponCFlagRage(a *Actor, cost int) {
	if a == nil || cost <= 0 {
		return
	}
	wep := a.Equipment["weapon"]
	if wep != nil && hasFlagToken(wep.Flags, "c") {
		back := int(math.Round(float64(cost) * 0.1))
		if back > 0 {
			a.Rage = minInt(255, a.Rage+back)
		}
	}
}

// weaponCritAndFlucModifiers computes club-specific hit/fluc/crit multipliers cleanly in Combat.
func weaponEnchantKeyForEx(ex string) string {
	switch ex {
	case "u", "f":
		return "u"
	case "i", "k":
		return "i"
	case "e":
		return "e"
	case "p":
		return "p"
	case "w":
		return "w"
	case "d":
		return "d"
	default:
		return ""
	}
}

var club3EnchantKeys = []string{"u", "i", "p", "e", "w", "d"}

var club3EnchantNames = map[string]string{
	"u": "灼焰",
	"i": "冰冻",
	"p": "剧毒",
	"e": "电气",
	"w": "音波",
	"d": "爆炸",
}

func calcClub2IntuitVars(lv int) (rangeBonusPct float64, flucMaxAdd int, critRatePct int, deflectBonusSec float64) {
	if lv <= 0 {
		return 0, 0, 0, 0
	}
	if lv > 6 {
		lv = 6
	}
	rangeTbl := []float64{0, 0.04, 0.08, 0.12, 0.16, 0.20, 0.25}
	flucTbl := []int{0, 5, 10, 15, 20, 25, 30}
	critTbl := []int{0, 2, 4, 6, 10, 12, 30}
	return rangeTbl[lv], flucTbl[lv], critTbl[lv], float64(lv) * 0.05
}

func calcClub4SteadyPct(a *Actor) float64 {
	if a == nil || a.ClubID != 4 || a.StationarySec < 1.0 {
		return 0
	}
	wk := "WN"
	if wep := a.Equipment["weapon"]; wep != nil {
		wk = strings.ToUpper(wep.Kind)
	}
	if !strings.HasPrefix(wk, "WG") && !strings.HasPrefix(wk, "WJ") {
		return 0
	}
	lv := a.SkillLevels["c4_stable"]
	if lv < 0 {
		lv = 0
	} else if lv > 6 {
		lv = 6
	}
	// 0->4%, 1->8%, 2->12%, 3->16%, 4->20%, 5->22%, 6->24%
	tbl := []float64{0.04, 0.08, 0.12, 0.16, 0.20, 0.22, 0.24}
	return tbl[lv]
}

func calcLegacyHitExp(attLevel, targetLevel int) int {
	return calcLegacyKillExp(attLevel, targetLevel)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
