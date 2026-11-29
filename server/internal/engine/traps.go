package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

const (
	TrapTriggerRadiusM       = 0.5 // 1.0m damage diameter
	TrapBaseDiscoverRadiusM  = 1.3 // 1.3m base discovery radius
	TrapBoostDiscoverRadiusM = 3.0 // 3.0m trap detector radius
	TrapTriggerImmuneSec     = 1.5
	NaturalTrapDudRatePct    = 15.0
)

func actorHasEquipFlag(a *Actor, flagCode string) bool {
	if a == nil || a.Equipment == nil {
		return false
	}
	for _, eq := range a.Equipment {
		if eq == nil || eq.Name == "" {
			continue
		}
		for _, f := range eq.Flags {
			if f == flagCode {
				return true
			}
		}
	}
	return false
}

func (w *SimWorld) actorHasMinesweeperInBag(a *Actor) bool {
	if a == nil {
		return false
	}
	for _, it := range a.Inventory {
		if it.Name != "" && it.Kind == "U" {
			return true
		}
	}
	return false
}

// actorTrapDiscoverRadius returns how far away (in meters) this actor spots hidden traps:
// 3.0m when carrying trap-detection equipment ("M"), minesweeper ("U"), or matched Club 5;
// otherwise 1.3m.
func (w *SimWorld) actorTrapDiscoverRadius(a *Actor) float64 {
	if a == nil {
		return TrapBaseDiscoverRadiusM
	}
	bonus := 0.0
	if a.ClubID == 5 {
		if lv := clampInt(a.SkillLevels["c5_caution"], 0, 5); lv > 0 {
			bonus += 0.2 * float64(lv) // up to 4.0m
		}
		if a.Level >= 3 && a.SkillChoices != nil && a.SkillChoices["c5_focus"] == "1" {
			bonus += 0.8
		}
	}
	if a.ClubID == 5 && w.isClubWeaponMatched(a) {
		return TrapBoostDiscoverRadiusM + bonus
	}
	if actorHasEquipFlag(a, "M") || w.actorHasMinesweeperInBag(a) {
		return TrapBoostDiscoverRadiusM + bonus
	}
	return TrapBaseDiscoverRadiusM + bonus
}

func (w *SimWorld) calcTrapEscapeRate(a *Actor, tr *Trap) float64 {
	if tr.Kind == "TOc" {
		return -1
	}
	esc := 8.0 + float64(a.Level)/3.0
	if stanceOrder[a.StanceIdx] == "stealth_defend" {
		esc *= 1.15
	}
	if tr.OwnerID == a.ID {
		esc *= 1.5
	}
	if actorHasEquipFlag(a, "M") || w.actorHasMinesweeperInBag(a) {
		esc *= 1.35
	}
	if a.ClubID == 5 {
		esc *= 1.25
		if lv := clampInt(a.SkillLevels["c5_caution"], 0, 5); lv > 0 {
			esc += float64(lv * 2) // c5_caution +2%~10%
		}
	}
	if esc > 90.0 {
		esc = 90.0
	}
	return esc
}

func (w *SimWorld) stepTrapsLocked(a *Actor, z *MapZone) {
	if a == nil || !a.Alive || z == nil || len(z.Traps) == 0 {
		return
	}
	if isTeleportInvuln(a) {
		return
	}
	if a.Player != nil && a.Player.TrapImmuneLeft > 0 {
		return
	}

	var triggered *Trap
	for _, tr := range z.Traps {
		// Invariant: NPCs NEVER trigger game-spawned natural map traps (OwnerID == 0).
		if a.IsBot && tr.OwnerID == 0 {
			continue
		}
		if TorusDistSq(a.X, a.Y, tr.X, tr.Y, MapSize) <= tr.RadiusM*tr.RadiusM {
			triggered = tr
			break
		}
	}
	if triggered == nil {
		return
	}

	delete(z.Traps, triggered.ID)
	if a.Player != nil {
		a.Player.TrapImmuneLeft = TrapTriggerImmuneSec
	}

	// 1. Check natural dud / misfire rate (wild traps) OR evasion rate
	if triggered.OwnerID == 0 && triggered.Kind != "TOc" {
		if w.rng.Float64()*100.0 < NaturalTrapDudRatePct {
			if !a.IsBot {
				w.pushLog(a.ID, "combat", fmt.Sprintf("踩中了陷阱「%s」，所幸触发装置哑火未引爆！", triggered.Name))
			}
			z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: a.X, Y: a.Y - 0.5, Text: "哑火", Color: "shield", TTL: 0.9})
			return
		}
	}

	esc := w.calcTrapEscapeRate(a, triggered)
	if w.rng.Float64()*100.0 < esc {
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("惊险避开了陷阱「%s」的引信！", triggered.Name))
		}
		z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: a.X, Y: a.Y - 0.5, Text: "回避陷阱", Color: "shield", TTL: 0.9})
		return
	}

	// 2. Check 'm' trap interception flag
	if triggered.Kind != "TOc" && triggered.Kind != "TO8" && triggered.Kind != "TOd" && actorHasEquipFlag(a, "m") {
		if w.rng.Intn(100) < 40 {
			if !a.IsBot {
				w.pushLog(a.ID, "combat", fmt.Sprintf("装备的【陷阱迎击】触发，成功抵消了「%s」的爆炸！", triggered.Name))
			}
			z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: a.X, Y: a.Y - 0.5, Text: "迎击免伤", Color: "shield", TTL: 1.0})
			return
		}
	}

	// 3. Calculate legacy trap damage
	var dmg int
	switch triggered.Kind {
	case "TOc":
		dmg = a.HP
	case "TOd":
		dmg = a.HP
		if a.Player != nil {
			a.Player.BgmEventBook = []string{"notYMCA"}
			a.Player.BgmEventReason = "异变事件 · 超级无敌我头四"
			a.Player.BgmEventLeft = 28.0
		}
	case "TO8":
		dmg = maxInt(1, a.HP/8)
	case "TOe":
		dmg = 300
		a.Ailments = "puiew"
		a.Injuries = "hbaf"
	default:
		half := maxInt(1, triggered.Effect/2)
		dmg = w.rng.Intn(half+1) + triggered.Effect/2
		if stanceOrder[a.StanceIdx] == "stealth_defend" {
			dmg = int(math.Round(float64(dmg) * 0.75))
		}
		if actorHasEquipFlag(a, "D") {
			dmg = int(math.Round(float64(dmg) * 0.5))
		}
		if dmg < 1 {
			dmg = 1
		}
	}

	var owner *Actor
	if triggered.OwnerID != 0 {
		owner = w.actors[triggered.OwnerID]
	}

	prefix := ""
	if triggered.OwnerID == a.ID {
		prefix = "你自己设置的"
	} else if triggered.OwnerName != "" {
		prefix = fmt.Sprintf("「%s」设置的", triggered.OwnerName)
	}

	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: triggered.OwnerID, Kind: "explosion",
		X: triggered.X, Y: triggered.Y, RadiusM: 1.0, TTL: 0.35,
	})
	z.SoundPings = append(z.SoundPings, SoundPing{
		ID: w.allocID(), Kind: "explosion", X: triggered.X, Y: triggered.Y, TTL: 2.0,
	})
	z.Floats = append(z.Floats, CombatFloat{
		ID: w.allocID(), X: a.X, Y: a.Y - 0.6, Text: fmt.Sprintf("-%d", dmg), Color: "recoil", Tags: []string{"陷阱"}, TTL: 1.1,
	})

	a.HP -= dmg
	a.LastDamagedAgo = 0
	if a.HP < 0 {
		a.HP = 0
	}
	if !a.IsBot {
		w.pushLog(a.ID, "combat", fmt.Sprintf("糟糕！触发了%s陷阱「%s」，受到 %d 点爆炸伤害！", prefix, triggered.Name, dmg))
	}

	if a.HP <= 0 {
		a.Alive = false
		if a.Player != nil {
			a.Player.Eliminated = true
		}
		w.spawnCorpseLocked(a)
		if owner != nil {
			owner.Kills++
			if !owner.IsBot {
				expGain := calcLegacyKillExp(owner.Level, a.Level)
				owner.Exp += expGain
				w.checkLevelUpLocked(owner)
				w.pushLog(owner.ID, "combat", fmt.Sprintf("你的陷阱「%s」击杀了「%s」（+%d 经验）！", triggered.Name, a.Name, expGain))
			}
			msg := fmt.Sprintf("【战况快报】「%s」踩中「%s」设置的陷阱「%s」阵亡！", a.Name, owner.Name, triggered.Name)
			if owner.Player != nil && owner.Player.KillMsg != "" {
				msg += fmt.Sprintf(" —— %s：「%s」", owner.Name, owner.Player.KillMsg)
			}
			w.broadcastGlobalLog("broadcast", msg)
		} else {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【战况快报】「%s」踩中战场陷阱「%s」身亡！", a.Name, triggered.Name))
		}
		if a.Player != nil && a.Player.LastWord != "" {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【临终遗言】%s：「%s」", a.Name, a.Player.LastWord))
		}
		if a.IsBot {
			w.tryEvolveHeroine(a)
			delete(w.actors, a.ID)
		} else if w.Mode == "demo" {
			a.HP = a.MaxHP
			a.SP = a.MaxSP
			a.Injuries = ""
			a.Ailments = ""
			a.ShieldFlashLeft = 0
			a.X, a.Y = MapCenter, MapCenter
			a.Alive = true
			if a.Player != nil {
				a.Player.Eliminated = false
			}
			w.pushLog(a.ID, "combat", "生命归零，测试沙盒模式已在广场中心复活重置。")
		}
		w.recountPlayersLocked()
	}
}

func (w *SimWorld) useMinesweeperLocked(a *Actor, hotbarSlot int, sweeper *config.ItemSpec) {
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	sweptNames := []string{}
	// First sweep all live traps inside the 3.0m enhanced detection circle
	r2 := TrapBoostDiscoverRadiusM * TrapBoostDiscoverRadiusM
	for tid, tr := range z.Traps {
		if TorusDistSq(a.X, a.Y, tr.X, tr.Y, MapSize) <= r2 {
			delete(z.Traps, tid)
			sweptNames = append(sweptNames, tr.Name)
		}
	}
	// If none within 3.0m, fall back to clearing 1 eligible trap anywhere on the map (legacy behavior)
	if len(sweptNames) == 0 {
		for tid, tr := range z.Traps {
			if tr.Effect >= sweeper.Effect || sweeper.Effect >= tr.Effect {
				delete(z.Traps, tid)
				sweptNames = append(sweptNames, tr.Name)
				break
			}
		}
	}
	if sweeper.Stack > 0 {
		sweeper.Stack--
		if sweeper.Stack == 0 {
			w.clearBagSlotLocked(a, hotbarSlot)
		}
	}
	if len(sweptNames) > 0 {
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」成功清除了 %d 处陷阱（%s）！", sweeper.Name, len(sweptNames), strings.Join(sweptNames, "、")))
	} else {
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」进行扫雷扫描，未发现强度 <=%d 的可清除陷阱。", sweeper.Name, sweeper.Effect))
	}
}
