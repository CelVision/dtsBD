package engine

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// NpcTypeName maps legacy PHPDTS $typeinfo numeric codes to display titles.
func NpcTypeName(typeID int) string {
	switch typeID {
	case 0:
		return "参战者"
	case 1:
		return "红杀将军"
	case 2:
		return "全息幻象"
	case 4:
		return "拟似意识"
	case 5:
		return "杏仁豆腐"
	case 6:
		return "黑幕"
	case 7:
		return "幻影执行官"
	case 8:
		return "管理员"
	case 9:
		return "红杀菁英（？）"
	case 11:
		return "真职人"
	case 12:
		return "未名存在"
	case 13:
		return "循环使者"
	case 14:
		return "数据碎片"
	case 15:
		return "抹杀使徒"
	case 19:
		return "参战者"
	case 20:
		return "英雄"
	case 21:
		return "武神"
	case 22:
		return "天神"
	case 25:
		return "佣兵"
	case 26:
		return "歌神"
	case 88:
		return "■■"
	case 89:
		return "残像回声"
	case 90, 91:
		return "各路党派"
	case 92:
		return "种火"
	case 99:
		return "迷之搬运工"
	default:
		return "战场 NPC"
	}
}

func isSentinelNpcType(typeID int) bool {
	switch typeID {
	case 1, 4, 7, 9, 13, 20, 21, 22, 26, 88, 92:
		return true
	default:
		return false
	}
}

func (w *SimWorld) npcDefsByType(typeID int) []*config.NpcDef {
	var out []*config.NpcDef
	for i := range w.gd.NPCs.NPCs {
		n := &w.gd.NPCs.NPCs[i]
		if n.TypeID == typeID {
			out = append(out, n)
		}
	}
	return out
}

func (w *SimWorld) findNpcDef(typeID int, name string) *config.NpcDef {
	for i := range w.gd.NPCs.NPCs {
		n := &w.gd.NPCs.NPCs[i]
		if n.TypeID == typeID && n.Name == name {
			return n
		}
	}
	return nil
}

func cloneValidItem(it *config.ItemSpec) *config.ItemSpec {
	if it == nil {
		return nil
	}
	name := strings.TrimSpace(it.Name)
	kind := strings.TrimSpace(it.Kind)
	if name == "" || kind == "" || kind == "N" {
		return nil
	}
	cp := it.Clone()
	cp.Name = name
	cp.Kind = kind
	_ = cp.Compile()
	return &cp
}

func (w *SimWorld) pickNpcWeapon(def *config.NpcDef) (config.ItemSpec, int) {
	if def != nil {
		if wep := cloneValidItem(def.Equipment.Weapon); wep != nil {
			if cid, ok := ClubIDForWeaponKind(wep.Kind); ok {
				if _, exists := w.gd.ClubsByID[cid]; exists {
					return *wep, cid
				}
			}
			return *wep, 2
		}
	}
	return w.gd.NewItemBySpec(config.ItemSpec{Name: "制式长刀", Kind: "WK", Effect: 85, Stack: -1}), 2
}

func (w *SimWorld) buildNpcEquipmentAndInventory(def *config.NpcDef) (map[string]*config.ItemSpec, []config.ItemSpec, int) {
	wep, clubID := w.pickNpcWeapon(def)
	eq := map[string]*config.ItemSpec{
		"weapon": &wep,
	}
	if def != nil {
		slotSrc := map[string]*config.ItemSpec{
			"body":      def.Equipment.Body,
			"head":      def.Equipment.Head,
			"arm":       def.Equipment.Arm,
			"foot":      def.Equipment.Foot,
			"accessory": def.Equipment.Accessory,
		}
		for slot, item := range slotSrc {
			if valid := cloneValidItem(item); valid != nil {
				eq[slot] = valid
			}
		}
	}

	var inv []config.ItemSpec
	if def != nil {
		for i := range def.Inventory {
			if valid := cloneValidItem(&def.Inventory[i]); valid != nil {
				inv = append(inv, *valid)
			}
		}
		for i := range def.Drops {
			if valid := cloneValidItem(&def.Drops[i]); valid != nil {
				inv = append(inv, *valid)
			}
		}
	}
	return eq, inv, clubID
}

func buildNpcProficiencies(def *config.NpcDef) map[string]int {
	base := 20
	if def != nil && def.Stats.Skill > 0 {
		base = def.Stats.Skill
	}
	pick := func(v int) int {
		if v > 0 {
			return v
		}
		return base
	}
	if def == nil {
		return map[string]int{"WP": base, "WK": base, "WC": base, "WG": base, "WD": base, "WF": base}
	}
	return map[string]int{
		"WP": pick(def.Proficiencies.WP),
		"WK": pick(def.Proficiencies.WK),
		"WC": pick(def.Proficiencies.WC),
		"WG": pick(def.Proficiencies.WG),
		"WD": pick(def.Proficiencies.WD),
		"WF": pick(def.Proficiencies.WF),
	}
}

func (w *SimWorld) spawnNpcFromDef(mapID int, def *config.NpcDef, x, y float64) *Actor {
	id := w.allocID()
	eq, inv, clubID := w.buildNpcEquipmentAndInventory(def)
	avatar := fmt.Sprintf("n_%d.gif", def.Avatar)
	if def.Avatar < 0 {
		avatar = "n_0.gif"
	}

	tier := "minion"
	radius := 0.48
	speedMult := 1.0 / 3.0
	hp := 220
	att := 26
	defStat := 14
	evolved := false

	switch def.TypeID {
	case 90, 91: // 各路党派 (0禁杂兵)
		tier = "minion"
		radius = 0.48
		speedMult = 1.0 / 3.0
		hp = 220
		att = 26
		defStat = 14
	case 92: // 种火 (0禁哨兵小怪)
		tier = "minion"
		radius = 0.45
		speedMult = 1.0 / 3.0
		hp = 130
		att = 22
		defStat = 24
	case 2: // 全息幻象 (1禁)
		tier = "hologram"
		radius = 0.62
		speedMult = 0.5
		hp = 480
		att = 40
		defStat = 28
	case 13: // 循环使者 / 妖精幻象 (1禁)
		tier = "hologram"
		radius = 0.62
		speedMult = 0.5
		hp = 600
		att = 44
		defStat = 32
	case 11: // 真职人 (1禁)
		tier = "artisan"
		radius = 0.55
		speedMult = 0.5
		hp = 680
		att = 50
		defStat = 36
		if def.Name == "便当盒" {
			hp = 1600
			att = 18
			defStat = 80
		}
	case 5: // 杏仁豆腐 (2禁)
		tier = "artisan"
		radius = 0.62
		speedMult = 2.0 / 3.0
		hp = 920
		att = 62
		defStat = 45
	case 6: // 黑幕 Acg_Xilin (2禁)
		tier = "boss"
		radius = 0.68
		speedMult = 2.0 / 3.0
		hp = 1350
		att = 68
		defStat = 50
	case 14: // 数据碎片 三女主 (2禁, 支持二阶段进化)
		tier = "boss"
		radius = 0.66
		isPhase2 := def.Name == "守卫者 静流" || def.Name == "战斗模式 梦美" || def.Name == "本气（？） 叶留佳"
		if isPhase2 {
			speedMult = 1.0
			hp = 1280
			att = 72
			defStat = 52
			evolved = true
		} else {
			speedMult = 0.85
			hp = 760
			att = 52
			defStat = 38
		}
	case 99: // 迷之搬运工 (3禁+补给)
		tier = "artisan"
		radius = 0.54
		speedMult = 1.0
		hp = 360
		att = 20
		defStat = 18
	default:
		if def.AIProfile.Tier != "" {
			tier = def.AIProfile.Tier
		} else if def.TypeID == 1 || def.TypeID == 88 {
			tier = "boss"
		}
		if def.Stats.MaxHP > 0 {
			hp = def.Stats.MaxHP
		}
		if def.Stats.Att > 0 {
			att = def.Stats.Att
		}
		if def.Stats.Def > 0 {
			defStat = def.Stats.Def
		}
		if tier == "boss" {
			radius = 0.70
			speedMult = 0.85
		} else {
			radius = 0.56
			speedMult = 0.75
		}
	}

	npcLevel := def.Stats.Level
	if npcLevel < 1 {
		npcLevel = 1
	}
	npcMoney := def.Stats.Money
	if npcMoney < 0 {
		npcMoney = 0
	}
	npcSP := 350
	if def.Stats.MaxSP > npcSP {
		npcSP = def.Stats.MaxSP
	}
	skillLevels := map[string]int{}
	skillChoices := map[string]string{}
	for skID, raw := range def.ClubSkills {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if lvl := npcSkillInt(m["lvl"]); lvl > 0 {
			skillLevels[skID] = lvl
		}
		if act := npcSkillInt(m["active"]); act > 0 {
			skillChoices["lock_"+skID] = "1"
		}
	}
	// Stagger initial patrol phases/timers deterministically by NPC ID so mobs never walk in lockstep
	initAngle := float64((id*137)%360) * (math.Pi / 180.0)
	initStrafeDir := 1.0
	if id%2 == 1 {
		initStrafeDir = -1.0
	}
	initStrafeTimer := 0.75 + float64(id%7)*0.22
	initThinkTimer := float64(id%5) * 0.25

	a := &Actor{
		ID:       id,
		MapID:    mapID,
		Name:     def.Name,
		IsBot:    true,
		Tier:     tier,
		NpcType:  def.TypeID,
		NpcDefID: def.ID,
		Evolved:  evolved,
		NPC: &NPCRuntime{
			TypeID:     def.TypeID,
			DefID:      def.ID,
			Evolved:    evolved,
			BossPhase:  1,
			HomeX:      x,
			HomeY:      y,
			CustomVars: make(map[string]any),
		},
		Level:          npcLevel,
		RadiusM:        radius,
		SpeedMult:      speedMult,
		Avatar:         avatar,
		ClubID:         clubID,
		StanceIdx:      1, // combat
		X:              x,
		Y:              y,
		HP:             hp,
		MaxHP:          hp,
		SP:             npcSP,
		MaxSP:          npcSP,
		BaseAtt:        att,
		BaseDef:        defStat,
		Rage:           maxInt(15, def.Stats.Rage),
		Money:          npcMoney,
		Proficiencies:  buildNpcProficiencies(def),
		SkillLevels:    skillLevels,
		SkillChoices:   skillChoices,
		Equipment:      eq,
		Inventory:      inv,
		Alive:          true,
		BotPatrolAngle: initAngle,
		BotThinkTimer:  initThinkTimer,
		BotStrafeDir:   initStrafeDir,
		BotStrafeTimer: initStrafeTimer,
	}
	w.syncActorGunStateLocked(a)
	w.actors[id] = a
	return a
}

func npcSkillInt(v any) int {
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case bool:
		if val {
			return 1
		}
		return 0
	default:
		return 0
	}
}

func isHiddingNpcType(typeID int) bool {
	switch typeID {
	case 2, 5, 6, 11, 12, 14, 15, 25, 89, 90, 91, 99:
		return true
	default:
		return false
	}
}

func (w *SimWorld) randNpcOpenMapLocked(avoidDeep, onlyCurrentlyOpen bool) (int, bool) {
	var pool []int
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || z.Meta.NoRandomNPC {
			continue
		}
		if onlyCurrentlyOpen && z.Meta.Restricted {
			continue
		}
		if avoidDeep && z.Meta.IsDeepZone {
			continue
		}
		pool = append(pool, mid)
	}
	if len(pool) == 0 {
		for _, mid := range w.zoneOrder {
			z := w.zones[mid]
			if z == nil {
				continue
			}
			if onlyCurrentlyOpen && z.Meta.Restricted {
				continue
			}
			if !z.Meta.NoRandomNPC {
				pool = append(pool, mid)
			}
		}
	}
	if len(pool) == 0 {
		return 0, false
	}
	return pool[w.rng.Intn(len(pool))], true
}

// spawnInitialWave seeds Stage 0 (0禁):
// - In quick mode: mirrors legacy npcdict spawn_npc_all (map_plan + spawn_rules init, Type 92 fireseeds deferred to DLC).
// - In demo mode: preserves lightweight deterministic Map 0 & open-map training targets.
func (w *SimWorld) spawnInitialWave() {
	if w.Mode == "quick" {
		w.spawnInitialWaveLegacy()
		return
	}
	type90 := w.npcDefsByType(90)
	type91 := w.npcDefsByType(91)
	var type92 []*config.NpcDef
	for _, n := range w.npcDefsByType(92) {
		if n.Name != "✦真实的火种" {
			type92 = append(type92, n)
		}
	}

	for zi, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		if mid == 0 && len(type90) > 0 {
			spawnSpots := [][2]float64{{58, 52}, {31, 38}, {45, 28}}
			for idx, pt := range spawnSpots {
				def := type90[idx%len(type90)]
				w.spawnNpcFromDef(mid, def, pt[0], pt[1])
			}
			continue
		}
		// Skip the non-anchor zone already closed in 0禁 initial 2-area restriction
		if z.Meta.Restricted {
			continue
		}

		// Non-zero open maps receive 2各路党派 + 1种火
		if len(type90) > 0 {
			pts := [][2]float64{{30, 33}, {60, 36}}
			for k, pt := range pts {
				def := type90[(zi+k)%len(type90)]
				w.spawnNpcFromDef(mid, def, pt[0], pt[1])
			}
		}

		// Check spawn_rules.json subMapOverrides for TypeID 92 (种火)
		var pickedSeed *config.NpcDef
		if subMap, ok := w.gd.SpawnRules.SubMapOverrides[92]; ok {
			for seedName, mapIDs := range subMap {
				for _, candidateID := range mapIDs {
					if candidateID == mid {
						if d := w.findNpcDef(92, seedName); d != nil {
							pickedSeed = d
							break
						}
					}
				}
				if pickedSeed != nil {
					break
				}
			}
		}
		if pickedSeed == nil && len(type92) > 0 {
			pickedSeed = type92[zi%len(type92)]
		}
		if pickedSeed != nil {
			w.spawnNpcFromDef(mid, pickedSeed, 42, 63)
		}
	}

	// Single TypeID 91 (数据残影-？？？) on an active open non-zero map
	if len(type91) > 0 {
		targetMap := 0
		for _, mid := range w.zoneOrder {
			if mid != 0 {
				if z := w.zones[mid]; z != nil && !z.Meta.Restricted {
					targetMap = mid
					break
				}
			}
		}
		if z := w.zones[targetMap]; z != nil {
			sx, sy := w.findSafeSpawn(z)
			w.spawnNpcFromDef(targetMap, type91[0], sx, sy)
		}
	}
}

func (w *SimWorld) spawnInitialWaveLegacy() {
	overriddenTypes := make(map[int]bool)

	// 1. Per-map fixed NPC plans (e.g. map_00 Type 1 红暮, map_32 Type 88 SCP), excluding deferred Type 92 fireseeds.
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		mDef := w.gd.MapsByID[mid]
		if mDef == nil || z.Meta.BranchIdx < 0 || z.Meta.BranchIdx >= len(mDef.Branches) {
			continue
		}
		br := mDef.Branches[z.Meta.BranchIdx]
		for typeID, count := range br.NPCSpawns {
			if typeID == 92 || count <= 0 {
				continue
			}
			defs := w.npcDefsByType(typeID)
			if typeID == 1 {
				if autoRed := w.findNpcDef(1, "红暮-自动托管"); autoRed != nil {
					defs = []*config.NpcDef{autoRed}
				}
			}
			if len(defs) == 0 {
				continue
			}
			overriddenTypes[typeID] = true
			for i := 0; i < count; i++ {
				def := defs[i%len(defs)]
				sx, sy := w.FindOpenActorSpawn(z)
				w.spawnNpcFromDef(mid, def, sx, sy)
			}
		}
	}

	// 2. Global init rules from spawn_rules.json (skipping deferred Type 92 fireseeds).
	for _, rule := range w.gd.SpawnRules.Rules {
		if rule.SpawnStage != "init" || rule.Num <= 0 || rule.TypeID == 92 {
			continue
		}
		if overriddenTypes[rule.TypeID] {
			continue
		}
		defs := w.npcDefsByType(rule.TypeID)
		if len(defs) == 0 {
			continue
		}
		excl := make(map[string]bool, len(rule.Exclude))
		for _, ex := range rule.Exclude {
			excl[ex] = true
		}
		var pool []*config.NpcDef
		for _, d := range defs {
			if !excl[d.Name] {
				pool = append(pool, d)
			}
		}
		if len(pool) == 0 {
			continue
		}
		avoidDeep := isHiddingNpcType(rule.TypeID)
		for i := 0; i < rule.Num; i++ {
			def := pool[i%len(pool)]
			var targetMid int
			switch rule.TargetMode {
			case "map_ids":
				if len(rule.MapIDs) == 0 {
					continue
				}
				cand := rule.MapIDs[w.rng.Intn(len(rule.MapIDs))]
				if w.zones[cand] == nil {
					continue
				}
				targetMid = cand
			default:
				m, ok := w.randNpcOpenMapLocked(avoidDeep, true)
				if !ok {
					continue
				}
				targetMid = m
			}
			tz := w.zones[targetMid]
			if tz == nil {
				continue
			}
			sx, sy := w.FindOpenActorSpawn(tz)
			w.spawnNpcFromDef(targetMid, def, sx, sy)
		}
	}

	// 3. Stage 0 (0禁): randomly deploy 1 of the 3 Phase-1 Data Fragment heroines onto an open map;
	// the remaining 2 heroines deploy at Stage 2 (2禁).
	openMaps := w.openMapIDsLocked()
	if len(openMaps) > 0 {
		heroineNames := []string{"风纪委员 静流", "讲解员 梦美", "喧哗少女 叶留佳"}
		pickedName := heroineNames[w.rng.Intn(len(heroineNames))]
		if hd := w.findNpcDef(14, pickedName); hd != nil {
			targetMid := openMaps[w.rng.Intn(len(openMaps))]
			if tz := w.zones[targetMid]; tz != nil {
				sx, sy := w.FindOpenActorSpawn(tz)
				w.spawnNpcFromDef(targetMid, hd, sx, sy)
				w.Match.SetVar("stage0_heroine", pickedName)
			}
		}
	}
}

// AdvanceRestrictionStage triggers the next禁区 stage (0->1->2->3+ forced end).
func (w *SimWorld) AdvanceRestrictionStage(requesterID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.advanceRestrictionStageLocked(true)
	_ = requesterID
}

func (w *SimWorld) broadcastGlobalLog(channel, text string) {
	for _, a := range w.actors {
		if !a.IsBot {
			w.pushLog(a.ID, channel, text)
		}
	}
}

func (w *SimWorld) openMapIDsLocked() []int {
	var out []int
	for _, mid := range w.zoneOrder {
		if z := w.zones[mid]; z != nil && !z.Meta.Restricted {
			out = append(out, mid)
		}
	}
	return out
}

func (w *SimWorld) advanceAreasLocked() (closedNames []string, allClosed bool) {
	start := w.Match.RestrictedCount
	end := start + w.Match.Rules.AreaAdd
	if end > len(w.Match.AreaOrder) {
		end = len(w.Match.AreaOrder)
	}
	for i := start; i < end; i++ {
		mid := w.Match.AreaOrder[i]
		if cz := w.zones[mid]; cz != nil {
			cz.Meta.Restricted = true
			closedNames = append(closedNames, cz.Meta.Name)
		}
	}
	w.Match.RestrictedCount = end

	open := w.openMapIDsLocked()
	if len(open) == 0 || w.Match.RestrictStage >= w.Match.Rules.MaxRestrictStages {
		return closedNames, true
	}

	// Build non-deepzone escape destination list for NPCs (matching legacy $npc_away_from_deepzones = 1)
	var nonDeepOpen []int
	var escOpen []int
	for _, mid := range open {
		mz := w.zones[mid]
		if mz == nil {
			continue
		}
		if !mz.Meta.NoEscTP {
			escOpen = append(escOpen, mid)
		}
		if !mz.Meta.IsDeepZone {
			nonDeepOpen = append(nonDeepOpen, mid)
		}
	}
	if len(escOpen) == 0 {
		escOpen = open
	}
	if len(nonDeepOpen) == 0 {
		nonDeepOpen = escOpen
	}

	// Evacuate all live players & non-sentinel NPCs from any restricted map (including Map 0)
	for _, a := range w.actors {
		if !a.Alive {
			continue
		}
		az := w.zones[a.MapID]
		if az == nil || !az.Meta.Restricted {
			continue
		}
		if !a.IsBot && (w.Match.Hacked || w.Match.HackLeftSec > 0) {
			continue
		}
		if a.IsBot && isSentinelNpcType(a.NpcType) {
			continue
		}
		var destID int
		if a.IsBot {
			destID = nonDeepOpen[w.rng.Intn(len(nonDeepOpen))]
		} else {
			destID = escOpen[w.rng.Intn(len(escOpen))]
		}
		if dz := w.zones[destID]; dz != nil {
			a.MapID = destID
			a.X, a.Y = w.FindOpenActorSpawn(dz)
			if !a.IsBot {
				w.pushLog(a.ID, "system", fmt.Sprintf("「%s」已是禁区，紧急撤离至「%s」！", az.Meta.Name, dz.Meta.Name))
			}
		}
	}
	return closedNames, false
}

func (w *SimWorld) spawnAcrossOpenMaps(def *config.NpcDef, openMaps []int, slotIdx int, preferMap0 bool) {
	if def == nil || len(openMaps) == 0 {
		return
	}
	targetMap := openMaps[slotIdx%len(openMaps)]
	if preferMap0 {
		for _, mid := range openMaps {
			if mid == 0 {
				targetMap = 0
				break
			}
		}
	}
	tz := w.zones[targetMap]
	if tz == nil {
		return
	}
	sx, sy := w.findSafeSpawn(tz)
	w.spawnNpcFromDef(targetMap, def, sx, sy)
}

func (w *SimWorld) advanceRestrictionStageLocked(broadcast bool) {
	if w.Match.IsEnded() {
		return
	}
	wasHacked := w.Match.Hacked || w.Match.HackLeftSec > 0
	// Mobile PC hack strictly lasts until the next restriction stage begins and never extends match time.
	w.Match.Hacked = false
	w.Match.HackLeftSec = 0
	w.Match.RestrictStage++
	w.Match.RestrictSec = w.Match.Rules.RestrictIntervalSec
	if w.Match.WeatherID <= 9 {
		w.Match.WeatherID = w.rng.Intn(10)
	}
	if wasHacked && broadcast {
		w.broadcastGlobalLog("broadcast", "【禁区重锁】新一轮禁区推进开始，此前「移动PC」的禁区解除效果已失效！")
	}

	closedNames, allClosed := w.advanceAreasLocked()
	closedStr := strings.Join(closedNames, "、")
	if allClosed {
		for _, a := range w.actors {
			if !a.Alive {
				continue
			}
			a.HP = 0
			a.Alive = false
			if a.Player != nil {
				a.Player.Eliminated = true
			}
			if !a.IsBot {
				w.pushLog(a.ID, "combat", "全图已沦为最终禁区，你未能逃离，已于禁区中死亡！")
			}
		}
		w.recountPlayersLocked()
		w.Match.Phase = MatchPhaseEnded
		w.Match.RestrictSec = 0
		w.Match.EndingType = "end1_all_restricted"
		w.Match.EndingReason = fmt.Sprintf("第 %d 禁（%s）关闭后，全图 11 区已全部沦为禁区，全员均在禁区中死亡（全部禁死），本局强制结束！", w.Match.RestrictStage, closedStr)
		if broadcast {
			w.broadcastGlobalLog("broadcast", "【终局 · 禁区全部禁死】"+w.Match.EndingReason)
		}
		return
	}

	if w.Match.RestrictStage >= 2 {
		w.Match.Phase = MatchPhaseCombo
	}
	if w.Mode == "quick" {
		w.spawnStageLootAndTrapsLocked(w.Match.RestrictStage)
	}
	openMaps := w.openMapIDsLocked()

	switch w.Match.RestrictStage {
	case 1: // 1禁：全息幻象 (Type 2) + 真职人 (Type 11) + 循环使者/妖精幻象 (Type 13)
		holos := w.npcDefsByType(2)
		for i, d := range holos {
			w.spawnAcrossOpenMaps(d, openMaps, i, false)
		}
		artisans := w.npcDefsByType(11)
		for i, d := range artisans {
			w.spawnAcrossOpenMaps(d, openMaps, i+2, false)
		}
		fairies := w.npcDefsByType(13)
		for i, d := range fairies {
			w.spawnAcrossOpenMaps(d, openMaps, i+4, false)
		}
		if broadcast {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【1禁开启 · 新增禁区: %s｜天气: %s】全息幻象与真职人（1/2 移速）及循环使者已部署！", closedStr, WeatherName(w.Match.WeatherID)))
		}

	case 2: // 2禁（连斗）：杏仁豆腐 (Type 5) + 黑幕 (Type 6) + 数据碎片三女主 (Type 14 Phase-1)
		tofus := w.npcDefsByType(5)
		idx := 0
		for round := 0; round < 2; round++ {
			for _, d := range tofus {
				w.spawnAcrossOpenMaps(d, openMaps, idx, false)
				idx++
			}
		}
		if xilin := w.findNpcDef(6, "Acg_Xilin"); xilin != nil {
			w.spawnAcrossOpenMaps(xilin, openMaps, 0, false)
			w.spawnAcrossOpenMaps(xilin, openMaps, 1, false)
		}
		stage0Heroine := ""
		if w.Match.Vars != nil {
			if s, ok := w.Match.Vars["stage0_heroine"].(string); ok {
				stage0Heroine = s
			}
		}
		heroinePhase1 := []string{"风纪委员 静流", "讲解员 梦美", "喧哗少女 叶留佳"}
		spawnIdx := 0
		for _, hName := range heroinePhase1 {
			if hName == stage0Heroine {
				continue
			}
			if hd := w.findNpcDef(14, hName); hd != nil {
				if hName == "风纪委员 静流" {
					if z33 := w.zones[33]; z33 != nil && !z33.Meta.Restricted {
						sx, sy := w.findSafeSpawn(z33)
						w.spawnNpcFromDef(33, hd, sx, sy)
						spawnIdx++
						continue
					}
				}
				w.spawnAcrossOpenMaps(hd, openMaps, spawnIdx, false)
				spawnIdx++
			}
		}
		if broadcast {
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【2禁 · 连斗开启｜新增禁区: %s｜天气: %s】杏仁豆腐、黑幕(Acg_Xilin)（2/3 移速）与 数据碎片·三女主（二段进化）已降临剩余安全区！", closedStr, WeatherName(w.Match.WeatherID)))
		}
	}
}

func (w *SimWorld) tryEvolveHeroine(target *Actor) bool {
	if !target.IsBot || target.Evolved || target.NpcType != 14 {
		return false
	}
	evoMap, ok := w.gd.NPCs.EvolveMap[target.NpcType]
	if !ok {
		return false
	}
	evoName, ok := evoMap[target.Name]
	if !ok || evoName == "" {
		return false
	}
	evoDef := w.findNpcDef(target.NpcType, evoName)
	if evoDef == nil {
		return false
	}
	oldName := target.Name
	eq, inv, clubID := w.buildNpcEquipmentAndInventory(evoDef)
	target.Name = evoDef.Name
	if evoDef.Avatar >= 0 {
		target.Avatar = fmt.Sprintf("n_%d.gif", evoDef.Avatar)
	}
	target.Evolved = true
	if target.NPC != nil {
		target.NPC.Evolved = true
		target.NPC.BossPhase = 2
	}
	target.Alive = true
	if evoDef.Stats.Level > 0 {
		target.Level = evoDef.Stats.Level
	}
	target.MaxHP = 1280
	target.HP = 1280
	target.SP = 400
	target.MaxSP = 400
	target.BaseAtt = 72
	target.BaseDef = 52
	target.SpeedMult = 1.0
	target.ClubID = clubID
	target.Equipment = eq
	target.Inventory = inv
	target.Proficiencies = buildNpcProficiencies(evoDef)
	target.ReloadLeft = 0
	target.FireSlowLeft = 0
	target.MagAmmo = 0
	w.syncActorGunStateLocked(target)
	target.Injuries = ""
	target.Ailments = ""
	target.StunLeft = 0
	target.SlowLeft = 0
	if evoDef.Stats.Money >= 0 {
		target.Money = evoDef.Stats.Money
	}

	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【数据碎片觉醒】「%s」突破限制，形态进化为「%s」（全速二阶段）！", oldName, evoDef.Name))
	return true
}

// npcAttackSpeedMult returns the tier-based attack rate ratio relative to player baseline (1.0).
// Small minions: 20%, Hologram/Artisan/Cycle/Porter: 33%, Tofu/Acg_Xilin: 40%, Heroines/Bosses: 50%.
func npcAttackSpeedMult(a *Actor) float64 {
	if a == nil || !a.IsBot {
		return 1.0
	}
	switch a.NpcType {
	case 14: // 数据碎片·三女主
		return 0.50
	case 5, 6: // 杏仁豆腐, 黑幕 Acg_Xilin
		return 0.40
	case 2, 11, 13, 99: // 全息幻象, 真职人, 循环使者, 搬运工
		return 0.33
	case 90, 91, 92: // 各路党派, 数据残影, 种火
		return 0.20
	}
	switch a.Tier {
	case "boss":
		return 0.50
	case "artisan", "hologram":
		return 0.33
	default:
		return 0.20
	}
}

// npcAIArchetype maps an NPC to one of 4 lightweight shared stateless AI archetypes
// ("guard", "patrol", "skirmisher", "hunter") without extra per-NPC allocations.
func npcAIArchetype(b *Actor) string {
	if b == nil {
		return "patrol"
	}
	if b.NpcType == 92 || (b.NpcType == 11 && b.Name == "便当盒") {
		return "guard"
	}
	switch b.NpcType {
	case 5, 6, 14, 1, 88:
		return "hunter"
	case 2, 11, 13, 99:
		return "skirmisher"
	}
	switch b.Tier {
	case "boss":
		return "hunter"
	case "hologram", "artisan":
		return "skirmisher"
	default:
		return "patrol"
	}
}

func (w *SimWorld) computeNpcIdleMoveLocked(z *MapZone, b *Actor, arch string) (mx, my, yaw float64) {
	if b.NPC == nil {
		return 0, 0, b.AimYaw
	}
	rt := b.NPC
	homeX, homeY := rt.HomeX, rt.HomeY
	phase := b.BotPatrolAngle
	hDx := WrapDelta(homeX-b.X, MapSize)
	hDy := WrapDelta(homeY-b.Y, MapSize)
	hDist := math.Hypot(hDx, hDy)

	roamR := 5.5
	walkSpd := 0.62
	pauseMin, pauseMax := 1.0, 2.2
	switch arch {
	case "guard":
		roamR = 2.4
		walkSpd = 0.50
		pauseMin, pauseMax = 1.8, 3.2
	case "skirmisher":
		roamR = 8.5
		walkSpd = 0.72
		pauseMin, pauseMax = 0.6, 1.3
	case "hunter":
		roamR = 14.0
		walkSpd = 0.78
		pauseMin, pauseMax = 0.35, 0.85
	}

	if hDist > roamR+3.5 {
		rt.HasIdleTarget = false
		rt.IdlePauseLeft = 0
		return (hDx / hDist) * walkSpd, (hDy / hDist) * walkSpd, math.Atan2(hDy, hDx)
	}

	if rt.IdlePauseLeft > 0 {
		rt.IdlePauseLeft -= Dt
		if rt.IdlePauseLeft < 0 {
			rt.IdlePauseLeft = 0
		}
		scanYaw := normalizeAngle(rt.IdleScanYaw + math.Sin(phase*0.9)*0.35)
		return 0, 0, scanYaw
	}

	needNewTarget := !rt.HasIdleTarget || rt.IdleTargetTTL <= 0
	if !needNewTarget {
		rt.IdleTargetTTL -= Dt
		txDx := WrapDelta(rt.IdleTargetX-b.X, MapSize)
		txDy := WrapDelta(rt.IdleTargetY-b.Y, MapSize)
		txDist := math.Hypot(txDx, txDy)
		if txDist < 0.65 {
			rt.HasIdleTarget = false
			rt.IdlePauseLeft = pauseMin + w.rng.Float64()*(pauseMax-pauseMin)
			rt.IdleScanYaw = normalizeAngle(b.AimYaw + (w.rng.Float64()-0.5)*1.2)
			return 0, 0, rt.IdleScanYaw
		}
		dirX, dirY := txDx/txDist, txDy/txDist
		return dirX * walkSpd, dirY * walkSpd, math.Atan2(dirY, dirX)
	}

	rad := b.RadiusM
	if rad <= 0 {
		rad = ActorRadius
	}
	chosenX, chosenY := homeX, homeY
	found := false
	for attempt := 0; attempt < 16; attempt++ {
		ang := w.rng.Float64() * math.Pi * 2
		r := roamR * (0.35 + 0.65*math.Sqrt(w.rng.Float64()))
		candX := clampFloat(homeX+math.Cos(ang)*r, 5.5, MapSize-5.5)
		candY := clampFloat(homeY+math.Sin(ang)*r, 5.5, MapSize-5.5)
		if z != nil {
			if circleHitsAnyObstacle(z, candX, candY, rad+0.25) {
				continue
			}
			midX := WrapCoord(b.X+WrapDelta(candX-b.X, MapSize)*0.5, MapSize)
			midY := WrapCoord(b.Y+WrapDelta(candY-b.Y, MapSize)*0.5, MapSize)
			if circleHitsAnyObstacle(z, midX, midY, rad+0.15) {
				continue
			}
		}
		chosenX, chosenY = candX, candY
		found = true
		break
	}
	if !found {
		rt.IdlePauseLeft = pauseMin
		rt.IdleScanYaw = normalizeAngle(b.AimYaw + 0.8)
		return 0, 0, rt.IdleScanYaw
	}

	rt.HasIdleTarget = true
	rt.IdleTargetX = chosenX
	rt.IdleTargetY = chosenY
	rt.IdleTargetTTL = 4.5 + w.rng.Float64()*3.0
	txDx := WrapDelta(chosenX-b.X, MapSize)
	txDy := WrapDelta(chosenY-b.Y, MapSize)
	txDist := math.Hypot(txDx, txDy)
	if txDist < 1e-4 {
		return 0, 0, b.AimYaw
	}
	dirX, dirY := txDx/txDist, txDy/txDist
	return dirX * walkSpd, dirY * walkSpd, math.Atan2(dirY, dirX)
}

func (w *SimWorld) steerAroundObstaclesLocked(z *MapZone, b *Actor, desiredX, desiredY float64) (float64, float64) {
	if z == nil || b == nil || b.NPC == nil {
		return desiredX, desiredY
	}
	rt := b.NPC
	if rt.HasLastPos && math.Hypot(rt.SmoothMoveX, rt.SmoothMoveY) > 0.2 {
		moved := math.Hypot(WrapDelta(b.X-rt.LastX, MapSize), WrapDelta(b.Y-rt.LastY, MapSize))
		if moved < 0.025 {
			rt.StuckSec += Dt
		} else {
			rt.StuckSec = math.Max(0, rt.StuckSec-Dt*2.0)
		}
	} else {
		rt.StuckSec = math.Max(0, rt.StuckSec-Dt*2.0)
	}
	rt.LastX, rt.LastY = b.X, b.Y
	rt.HasLastPos = true

	mag := math.Hypot(desiredX, desiredY)
	if mag < 1e-4 {
		if rt.SteerAvoidLeft > 0 {
			rt.SteerAvoidLeft = math.Max(0, rt.SteerAvoidLeft-Dt)
		}
		return 0, 0
	}
	dirX, dirY := desiredX/mag, desiredY/mag
	baseAng := math.Atan2(dirY, dirX)
	rad := b.RadiusM
	if rad <= 0 {
		rad = ActorRadius
	}

	probeClear := func(ang float64, dists ...float64) bool {
		ca, sa := math.Cos(ang), math.Sin(ang)
		for _, d := range dists {
			px := WrapCoord(b.X+ca*d, MapSize)
			py := WrapCoord(b.Y+sa*d, MapSize)
			if circleHitsAnyObstacle(z, px, py, rad+0.15) {
				return false
			}
		}
		return true
	}

	forwardClear := probeClear(baseAng, 0.95, 1.75)
	if rt.SteerAvoidLeft > 0 {
		rt.SteerAvoidLeft -= Dt
		if rt.SteerAvoidLeft < 0 {
			rt.SteerAvoidLeft = 0
		}
		if forwardClear && probeClear(baseAng, 2.3) && rt.StuckSec < 0.15 {
			return desiredX, desiredY
		}
		for _, off := range []float64{math.Pi / 4, math.Pi / 2, math.Pi * 0.75} {
			candAng := baseAng + rt.SteerAvoidDir*off
			if probeClear(candAng, 0.95, 1.65) {
				return math.Cos(candAng) * mag, math.Sin(candAng) * mag
			}
		}
	}

	if forwardClear && rt.StuckSec < 0.30 {
		return desiredX, desiredY
	}

	// Evaluate left vs right whisker offsets
	firstSign := 1.0
	if b.ID%2 == 1 {
		firstSign = -1.0
	}
	if rt.SteerAvoidDir != 0 {
		firstSign = rt.SteerAvoidDir
	}
	for _, off := range []float64{math.Pi / 4, math.Pi / 2, math.Pi * 0.75} {
		for _, s := range []float64{firstSign, -firstSign} {
			candAng := baseAng + s*off
			if probeClear(candAng, 0.95, 1.75) {
				rt.SteerAvoidDir = s
				rt.SteerAvoidLeft = 0.55
				return math.Cos(candAng) * mag, math.Sin(candAng) * mag
			}
		}
	}
	return desiredX, desiredY
}

func (w *SimWorld) fireBossDanmaku(z *MapZone, b *Actor) {
	prof := w.gd.Weapons.Profiles["WG"]
	rate := npcAttackSpeedMult(b)
	b.AttackCD = 1.25 / rate
	for _, off := range []float64{-0.32, -0.16, 0, 0.16, 0.32} {
		w.spawnProjectile(z, b, "bullet", b.AimYaw+off, prof.ProjectileMps*0.55, 16.0, "WG", 0.65, 0, 0, "", 0)
	}
	z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: b.X, Y: b.Y, TTL: 1.8})
}

func (w *SimWorld) driveBot(b *Actor) {
	z := w.zones[b.MapID]
	arch := npcAIArchetype(b)
	angStep := 0.42
	switch arch {
	case "guard":
		angStep = 0.28
	case "skirmisher":
		angStep = 0.56
	case "hunter":
		angStep = 0.36
	}
	b.BotPatrolAngle += Dt * angStep
	b.BotThinkTimer -= Dt
	b.BotStrafeTimer -= Dt
	if b.BotStrafeTimer <= 0 {
		baseStrafe := 1.75 + float64(b.ID%4)*0.2
		if arch == "skirmisher" {
			baseStrafe = 1.35 + float64(b.ID%3)*0.2
		} else if arch == "hunter" {
			baseStrafe = 1.55 + float64(b.ID%3)*0.25
		}
		b.BotStrafeTimer = baseStrafe
		if b.BotStrafeDir >= 0 {
			b.BotStrafeDir = -1
		} else {
			b.BotStrafeDir = 1
		}
	}

	var provokedID uint64
	if b.NPC != nil {
		if b.NPC.AggroTargetID != 0 {
			tgt := w.actors[b.NPC.AggroTargetID]
			if tgt == nil || !tgt.Alive || tgt.MapID != b.MapID || isActorPhasedOrGhost(tgt) ||
				w.isHiddenFrom(tgt, b, TorusDistSq(b.X, b.Y, tgt.X, tgt.Y, MapSize)) {
				b.NPC.AggroTargetID = 0
				b.NPC.AggroTimer = 0
			}
		}
		if b.NPC.AggroTimer > 0 {
			b.NPC.AggroTimer -= Dt
			if b.NPC.AggroTimer <= 0 {
				b.NPC.AggroTimer = 0
				b.NPC.AggroTargetID = 0
			}
		}
		provokedID = b.NPC.AggroTargetID
	}

	// Tier-specific aggro & leash rules (Gameplay 2 Sec 7)
	passiveR := 4.0 // neutral minions only aggro when very close
	aggroR := 8.5   // minion leash radius after provoked
	switch b.Tier {
	case "hologram":
		passiveR = 7.5
		aggroR = 13.5
	case "artisan":
		if b.NpcType == 5 { // 杏仁豆腐 active hunter
			passiveR = 18.0
			aggroR = 18.0
		} else {
			passiveR = 13.5
			aggroR = 15.0
		}
	case "boss":
		if b.NpcType == 14 && !b.Evolved { // Neutral Phase-1 Data-Fragment heroine until approached/hit
			passiveR = 5.5
			aggroR = 14.0
		} else if b.NpcType == 1 { // 无月之影 红暮 using standard NPC AI on sight/provocation
			passiveR = 11.0
			aggroR = 18.0
		} else {
			passiveR = 18.0
			aggroR = 18.0
		}
	}

	var nearest *Actor
	bestD2 := aggroR * aggroR
	aggroMult := func(cand *Actor) float64 {
		m := 1.0
		if cand.ClubID == 5 {
			if slv := clampInt(cand.SkillLevels["c5_sneak"], 0, 5); slv > 0 {
				m -= 0.08 * float64(slv)
			}
			if cand.Level >= 3 && cand.SkillChoices != nil && cand.SkillChoices["c5_focus"] == "2" {
				m -= 0.15
			}
			if m < 0.4 {
				m = 0.4
			}
		}
		return m
	}
	candidates := w.humanActors
	if len(candidates) > 0 {
		for _, cand := range candidates {
			if !cand.Alive || cand.MapID != b.MapID {
				continue
			}
			d2 := TorusDistSq(b.X, b.Y, cand.X, cand.Y, MapSize)
			scale := aggroMult(cand)
			effPassive := passiveR * scale
			effAggro := aggroR * scale
			if w.isHiddenFrom(cand, b, d2) || d2 >= bestD2 || d2 >= effAggro*effAggro {
				continue
			}
			if cand.ID == provokedID || d2 <= effPassive*effPassive {
				bestD2 = d2
				nearest = cand
			}
		}
	} else {
		for _, cand := range w.actors {
			if cand.IsBot || !cand.Alive || cand.MapID != b.MapID {
				continue
			}
			d2 := TorusDistSq(b.X, b.Y, cand.X, cand.Y, MapSize)
			scale := aggroMult(cand)
			effPassive := passiveR * scale
			effAggro := aggroR * scale
			if w.isHiddenFrom(cand, b, d2) || d2 >= bestD2 || d2 >= effAggro*effAggro {
				continue
			}
			if cand.ID == provokedID || d2 <= effPassive*effPassive {
				bestD2 = d2
				nearest = cand
			}
		}
	}

	finalizeMoveAndYaw := func(desiredMX, desiredMY, desiredYaw float64, actionBit uint32, aimDistM float64, maxTurnRate float64) {
		steeredMX, steeredMY := w.steerAroundObstaclesLocked(z, b, desiredMX, desiredMY)
		if b.NPC != nil {
			alpha := math.Min(1.0, Dt*8.5)
			b.NPC.SmoothMoveX += (steeredMX - b.NPC.SmoothMoveX) * alpha
			b.NPC.SmoothMoveY += (steeredMY - b.NPC.SmoothMoveY) * alpha
			if math.Hypot(desiredMX, desiredMY) < 0.01 && math.Hypot(b.NPC.SmoothMoveX, b.NPC.SmoothMoveY) < 0.05 {
				b.NPC.SmoothMoveX = 0
				b.NPC.SmoothMoveY = 0
			}
			steeredMX, steeredMY = b.NPC.SmoothMoveX, b.NPC.SmoothMoveY
		}
		diff := normalizeAngle(desiredYaw - b.AimYaw)
		maxStep := maxTurnRate * Dt
		if diff > maxStep {
			diff = maxStep
		} else if diff < -maxStep {
			diff = -maxStep
		}
		smoothYaw := normalizeAngle(b.AimYaw + diff)
		b.LastInput = protocol.InputFrame{
			MoveX:     steeredMX,
			MoveY:     steeredMY,
			AimYaw:    smoothYaw,
			ActionBit: actionBit,
			AimDistM:  aimDistM,
		}
	}

	if nearest == nil {
		if b.NPC != nil {
			b.NPC.CombatMoveMode = 0
			if b.NPC.StuckSec >= 0.85 {
				b.NPC.HasIdleTarget = false
				b.NPC.StuckSec = 0
			}
		}
		mx, my, yaw := w.computeNpcIdleMoveLocked(z, b, arch)
		finalizeMoveAndYaw(mx, my, yaw, 0, 0, 2.8)
		return
	}

	if b.NPC != nil {
		b.NPC.IdlePauseLeft = 0
	}

	dx := WrapDelta(nearest.X-b.X, MapSize)
	dy := WrapDelta(nearest.Y-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1e-4 {
		dist = 1e-4
	}
	fx, fy := dx/dist, dy/dist
	// Check obstacle clearance along current strafe vector before keeping it
	if b.BotStrafeDir == 0 {
		b.BotStrafeDir = 1
	}
	sx, sy := -fy*b.BotStrafeDir, fx*b.BotStrafeDir
	if z != nil && b.BotStrafeTimer < 1.2 {
		checkX := WrapCoord(b.X+sx*1.3, MapSize)
		checkY := WrapCoord(b.Y+sy*1.3, MapSize)
		if circleHitsAnyObstacle(z, checkX, checkY, ActorRadius+0.2) {
			oppX := WrapCoord(b.X-sx*1.3, MapSize)
			oppY := WrapCoord(b.Y-sy*1.3, MapSize)
			if !circleHitsAnyObstacle(z, oppX, oppY, ActorRadius+0.2) {
				b.BotStrafeDir = -b.BotStrafeDir
				b.BotStrafeTimer = 1.6
				sx, sy = -sx, -sy
			}
		}
	}

	desiredYaw := math.Atan2(dy, dx)
	wepKey := w.equippedWeaponKey(b)
	isCloseMelee := wepKey == "WK" || wepKey == "WP" || wepKey == "WN"
	atkRange := 11.5
	idealMin, idealMax := 5.5, 9.5
	switch {
	case isCloseMelee:
		atkRange = 2.3
		idealMin, idealMax = 0.9, 1.9
	case wepKey == "WF":
		atkRange = 4.3
		idealMin, idealMax = 2.0, 3.8
	case wepKey == "WD":
		atkRange = 4.5
		idealMin, idealMax = 2.2, 4.0
	}

	mode := 0
	if b.NPC != nil {
		mode = b.NPC.CombatMoveMode
	}
	enterAdv := idealMax + 0.45
	exitAdv := idealMax - 0.35
	enterRet := idealMin - 0.35
	exitRet := idealMin + 0.35
	if arch == "guard" {
		enterAdv = atkRange*0.95 + 0.35
		exitAdv = atkRange*0.95 - 0.35
		enterRet = idealMin*0.65 - 0.25
		exitRet = idealMin*0.65 + 0.25
	} else if arch == "patrol" {
		enterRet = idealMin*0.75 - 0.25
		exitRet = idealMin*0.75 + 0.25
	}

	switch mode {
	case 1:
		if dist <= exitAdv {
			mode = 0
		}
	case -1:
		if dist >= exitRet {
			mode = 0
		}
	default:
		if dist > enterAdv {
			mode = 1
		} else if dist < enterRet {
			mode = -1
		}
	}
	if b.NPC != nil {
		b.NPC.CombatMoveMode = mode
	}

	var dmx, dmy float64
	switch arch {
	case "guard":
		switch mode {
		case 1:
			dmx, dmy = fx*0.65, fy*0.65
		case -1:
			dmx, dmy = -fx*0.6, -fy*0.6
		}
	case "patrol":
		switch mode {
		case 1:
			dmx, dmy = fx, fy
		case -1:
			dmx, dmy = -fx, -fy
		}
	case "skirmisher":
		switch mode {
		case 1:
			dmx, dmy = fx*0.85+sx*0.42, fy*0.85+sy*0.42
		case -1:
			dmx, dmy = -fx*0.82+sx*0.52, -fy*0.82+sy*0.52
		default:
			dmx, dmy = sx*0.85, sy*0.85
		}
	default: // "hunter": full-speed aggressive weaving + mobility + skills
		switch mode {
		case 1:
			dmx, dmy = fx*0.85+sx*0.5, fy*0.85+sy*0.5
		case -1:
			dmx, dmy = -fx*0.7+sx*0.7, -fy*0.7+sy*0.7
		default:
			dmx, dmy = sx, sy
		}
	}

	var actionBit uint32
	if arch == "hunter" && b.MobilityCD == 0 && w.isClubWeaponMatched(b) {
		if (isCloseMelee && dist > 3.2 && dist < 7.5) || (!isCloseMelee && dist < 3.5) {
			actionBit |= protocol.ActionMobilityTap
		}
	}

	aimDistM := math.Min(11.5, math.Max(2.0, dist))
	cadence := 1.35
	switch b.Tier {
	case "hologram":
		cadence = 0.95
	case "artisan":
		cadence = 0.72
	case "boss":
		cadence = 0.62
	}
	rate := npcAttackSpeedMult(b)

	if b.BotThinkTimer <= 0 && b.AttackCD == 0 && dist <= atkRange {
		if b.NpcType == 6 && b.Name == "Acg_Xilin" {
			if z != nil {
				w.fireBossDanmaku(z, b)
				b.BotThinkTimer = 1.3 / rate
				finalizeMoveAndYaw(dmx, dmy, desiredYaw, actionBit, aimDistM, 6.5)
				return
			}
		}
		if (b.Tier == "artisan" || b.Tier == "boss") && b.ActiveCD == 0 && w.isClubWeaponMatched(b) && !strings.HasPrefix(wepKey, "WD") {
			actionBit |= protocol.ActionActive
		} else {
			actionBit |= protocol.ActionAttack
		}
		b.BotThinkTimer = cadence / rate
	}

	// WD bots detonate armed mines when target comes within blast radius
	if wepKey == "WD" && z != nil {
		for _, m := range z.Mines {
			if m.OwnerID == b.ID && m.ArmLeft == 0 && TorusDistSq(m.X, m.Y, nearest.X, nearest.Y, MapSize) <= m.RadiusM*m.RadiusM {
				w.detonateMinesLocked(b)
				break
			}
		}
	}

	finalizeMoveAndYaw(dmx, dmy, desiredYaw, actionBit, aimDistM, 6.5)
}

// AllBotsSummary returns live bot ActorViews across all maps for tests and diagnostics.
func (w *SimWorld) AllBotsSummary() []protocol.ActorView {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []protocol.ActorView
	for _, a := range w.actors {
		if a.IsBot && a.Alive {
			v := w.toActorView(a, true)
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
