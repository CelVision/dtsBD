package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

func trimTrailingEmptyBagSlots(a *Actor) {
	n := len(a.Inventory)
	for n > 0 && a.Inventory[n-1].Name == "" {
		n--
	}
	if n == 0 {
		a.Inventory = nil
	} else {
		a.Inventory = a.Inventory[:n]
	}
}

func (w *SimWorld) firstEmptyBagIndex(a *Actor) int {
	for i := 0; i < MaxBagSlots; i++ {
		if i >= len(a.Inventory) || a.Inventory[i].Name == "" {
			return i
		}
	}
	return -1
}

func (w *SimWorld) bagSlotPtrLocked(a *Actor, hotbarSlot int) (*config.ItemSpec, bool) {
	idx := hotbarSlot - 2
	if idx < 0 || idx >= MaxBagSlots || idx >= len(a.Inventory) || a.Inventory[idx].Name == "" {
		return nil, false
	}
	return &a.Inventory[idx], true
}

func (w *SimWorld) setBagSlotLocked(a *Actor, hotbarSlot int, item config.ItemSpec) bool {
	idx := hotbarSlot - 2
	if idx < 0 || idx >= MaxBagSlots {
		return false
	}
	for len(a.Inventory) <= idx {
		a.Inventory = append(a.Inventory, config.ItemSpec{})
	}
	a.Inventory[idx] = item
	trimTrailingEmptyBagSlots(a)
	return true
}

func (w *SimWorld) clearBagSlotLocked(a *Actor, hotbarSlot int) {
	idx := hotbarSlot - 2
	if idx < 0 || idx >= len(a.Inventory) {
		return
	}
	a.Inventory[idx] = config.ItemSpec{}
	trimTrailingEmptyBagSlots(a)
}

func (w *SimWorld) addBagItemLocked(a *Actor, item config.ItemSpec) int {
	idx := w.firstEmptyBagIndex(a)
	if idx < 0 {
		return 0
	}
	w.setBagSlotLocked(a, idx+2, item)
	return idx + 2
}

func (w *SimWorld) resetWeaponRuntimeLocked(a *Actor, wepKey string) {
	a.IsCharging = false
	a.ChargeElapsed = 0
	a.DashLeft = 0
	a.RollLeft = 0
	a.PhaseWindup = 0
	a.PhaseLeft = 0
	a.SprintAccel = 0
	a.IsSprinting = false
	a.IsStealthing = false
	a.DeflectLeft = 0
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.ComboStep = 0
	a.ReloadLeft = 0
	a.ReloadAmmoSlot = -1
	a.PendingBurstHits = 0
	a.BurstTimer = 0
	if wepKey == "WG" || wepKey == "WJ" {
		a.MagMax = w.magSizeForWeapon(wepKey)
		a.MagAmmo = a.MagMax
	}
}

// EquipFromBag moves an equipment item from bag slot (2..7) to the corresponding
// equipment slot and swaps any previous piece back into the bag.
func (w *SimWorld) EquipFromBag(id uint64, hotbarSlot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	itemPtr, okSlot := w.bagSlotPtrLocked(a, hotbarSlot)
	if !okSlot {
		return
	}
	item := *itemPtr
	slot := EquipSlotForKind(item.Kind)
	if slot == "" {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」不是可穿戴装备。", item.Name))
		return
	}
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	prev := a.Equipment[slot]
	copied := item
	a.Equipment[slot] = &copied

	if prev != nil && prev.Name != "" && !(slot == "weapon" && prev.Kind == "WN") {
		w.setBagSlotLocked(a, hotbarSlot, *prev)
	} else {
		w.clearBagSlotLocked(a, hotbarSlot)
	}

	if slot == "weapon" {
		wepKey := w.equippedWeaponKey(a)
		w.resetWeaponRuntimeLocked(a, wepKey)
		club := w.gd.ClubsByID[a.ClubID]
		if w.isClubWeaponMatched(a) && club != nil {
			w.pushLog(id, "loot", fmt.Sprintf("已装备「%s」(%s)，与社团「%s」契合，社团特殊技能与被动已激活。", copied.Name, wepKey, club.Name))
		} else if club != nil {
			w.pushLog(id, "system", fmt.Sprintf("已装备「%s」(%s)——与社团「%s」(%s系)不匹配！可使用武器基础攻击，但社团特殊技能与被动已禁用。", copied.Name, wepKey, club.Name, club.PrimaryWeaponKey))
		}
		return
	}
	w.pushLog(id, "loot", fmt.Sprintf("已装备「%s」至 %s 槽位。", copied.Name, slot))
}

// UnequipSlot removes an equipped item from weapon/body/head/arm/foot/accessory and places it in the bag.
func (w *SimWorld) UnequipSlot(id uint64, slot string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	switch slot {
	case "weapon", "body", "head", "arm", "foot", "accessory":
	default:
		return
	}
	if a.Equipment == nil {
		return
	}
	eq := a.Equipment[slot]
	if eq == nil || eq.Name == "" {
		return
	}
	if slot == "weapon" && eq.Kind == "WN" {
		w.pushLog(id, "loot", "当前已经是空手状态。")
		return
	}
	copied := *eq
	bagSlot := w.addBagItemLocked(a, copied)
	if bagSlot == 0 {
		w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法卸下「%s」！", eq.Name))
		return
	}
	if slot == "weapon" {
		a.Equipment["weapon"] = &config.ItemSpec{Name: "空手", Kind: "WN", Effect: 0, Stack: -1}
		w.resetWeaponRuntimeLocked(a, "WN")
	} else {
		delete(a.Equipment, slot)
	}
	w.pushLog(id, "loot", fmt.Sprintf("已卸下「%s」并放入背包 %d 号位。", copied.Name, bagSlot))
}

// HealInjury bandages one injured part (head/chest/arm/foot) for 50 SP.
func (w *SimWorld) HealInjury(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if a.Injuries == "" {
		w.pushLog(id, "system", "当前无部位受伤，无需包扎。")
		return
	}
	if a.SP < 50 {
		w.pushLog(id, "system", "体力不足 50，无法包扎伤口。")
		return
	}
	a.SP -= 50
	a.Injuries = a.Injuries[1:]
	w.pushLog(id, "system", "消耗 50 体力完成部位伤口包扎。")
}

// HealAilment cures one abnormal ailment (poison/burn/freeze/paralysis/confusion) for 200 SP.
func (w *SimWorld) HealAilment(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if a.Ailments == "" {
		w.pushLog(id, "system", "当前无异常状态。")
		return
	}
	if a.SP < 200 {
		w.pushLog(id, "system", "体力不足 200，无法净化异常状态。")
		return
	}
	a.SP -= 200
	a.Ailments = a.Ailments[1:]
	w.pushLog(id, "system", "消耗 200 体力解除一项异常状态。")
}

// CraftRecipe checks whether all recipe ingredients exist in the player's 2~7 bag,
// consumes them in place, and places the result into the first empty slot (or ground if full).
func (w *SimWorld) CraftRecipe(id uint64, recipeIdx int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if recipeIdx < 0 || recipeIdx >= len(w.gd.Recipes.Recipes) {
		return
	}
	rec := w.gd.Recipes.Recipes[recipeIdx]

	usedBag := make([]bool, len(a.Inventory))
	for _, reqName := range rec.Stuff {
		found := false
		for bi, it := range a.Inventory {
			if it.Name == "" {
				continue
			}
			if !usedBag[bi] && it.Name == reqName {
				usedBag[bi] = true
				found = true
				break
			}
		}
		if !found {
			w.pushLog(id, "loot", fmt.Sprintf("合成「%s」失败：包裹缺少材料「%s」。", rec.Result.Name, reqName))
			return
		}
	}

	for bi := range a.Inventory {
		if usedBag[bi] {
			a.Inventory[bi] = config.ItemSpec{}
		}
	}
	trimTrailingEmptyBagSlots(a)

	res := rec.Result
	_ = res.Compile()
	if slot := w.addBagItemLocked(a, res); slot > 0 {
		w.pushLog(id, "loot", fmt.Sprintf("合成成功！获得「%s」放入背包 %d 号位。", res.Name, slot))
	} else {
		if z := w.zones[a.MapID]; z != nil {
			gid := w.allocID()
			z.Items[gid] = &GroundItem{ID: gid, Item: res, X: a.X, Y: a.Y, Tier: "ground"}
		}
		w.pushLog(id, "loot", fmt.Sprintf("合成成功！「%s」因包裹已满掉落在脚下。", res.Name))
	}
}

// UpgradeSkill spends 1 skill point on universal essential skills (s_hp/s_ad/f_heal)
// or the player's current club mobility/passive/active skills.
func (w *SimWorld) UpgradeSkill(id uint64, skillID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if a.SkillPoints <= 0 {
		w.pushLog(id, "system", "技能点不足。")
		return
	}
	if a.SkillLevels == nil {
		a.SkillLevels = make(map[string]int)
	}

	switch skillID {
	case "s_hp":
		if a.SkillLevels[skillID] >= 5 {
			w.pushLog(id, "system", "生命强化已达上限。")
			return
		}
		a.SkillPoints--
		a.SkillLevels[skillID]++
		a.MaxHP += 60
		a.HP = minInt(a.MaxHP, a.HP+60)
		w.pushLog(id, "system", fmt.Sprintf("升级「生命强化 Lv.%d」，最大生命 +60！", a.SkillLevels[skillID]))
	case "s_ad":
		if a.SkillLevels[skillID] >= 5 {
			w.pushLog(id, "system", "攻防强化已达上限。")
			return
		}
		a.SkillPoints--
		a.SkillLevels[skillID]++
		a.BaseAtt += 12
		a.BaseDef += 12
		w.pushLog(id, "system", fmt.Sprintf("升级「攻防强化 Lv.%d」，基础攻防 +12！", a.SkillLevels[skillID]))
	case "f_heal":
		a.SkillPoints--
		a.SkillLevels[skillID]++
		a.HP = a.MaxHP
		a.SP = a.MaxSP
		a.Injuries = ""
		a.Ailments = ""
		w.pushLog(id, "system", "发动「自愈」，生命与体力全满并清除伤势/异常！")
	default:
		club := w.gd.ClubsByID[a.ClubID]
		if club == nil {
			return
		}
		valid := skillID == club.Mobility.ID || skillID == club.Passive.ID || skillID == club.Active.ID
		if !valid {
			w.pushLog(id, "system", fmt.Sprintf("技能 %s 不属于当前社团。", skillID))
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
		if skillID == "wd_multi_mine" {
			w.pushLog(id, "system", fmt.Sprintf("社团技能「多雷同步部署」提升至 Lv.%d，最大同时部署爆炸物上限提升至 %d 枚！", a.SkillLevels[skillID], w.maxDeployedMines(a)))
		} else {
			w.pushLog(id, "system", fmt.Sprintf("社团技能「%s」提升至 Lv.%d！", skillID, a.SkillLevels[skillID]))
		}
	}
}

// BuyShopItem starts a 0.6s short channel to purchase an item from shop_catalog.
func (w *SimWorld) BuyShopItem(id uint64, itemIdx int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil || !z.Meta.IsShop {
		w.pushLog(id, "system", "当前所在区域没有开放商店（请前往「无月之影」或商店标签地图）。")
		return
	}
	if itemIdx < 0 || itemIdx >= len(w.gd.Shops.Items) {
		return
	}
	entry := w.gd.Shops.Items[itemIdx]
	if a.Money < entry.Price {
		w.pushLog(id, "system", fmt.Sprintf("金钱不足，需要 %d 元（当前 %d 元）。", entry.Price, a.Money))
		return
	}
	a.Channel = ChannelState{
		Active:        true,
		Kind:          "buy_shop",
		Label:         fmt.Sprintf("购买「%s」", entry.Item.Name),
		TotalSec:      0.6,
		LeftSec:       0.6,
		MoveCancels:   true,
		DamageCancels: true,
		ItemIdx:       itemIdx,
	}
}

// StartLootCorpse starts a 0.8s short channel to take money (itemIdx == -1) or an item from a nearby corpse.
// targetSlot in 2..7 places/swaps into that exact bag slot on completion; 0 picks the first empty slot.
func (w *SimWorld) StartLootCorpse(id uint64, corpseID uint64, itemIdx int, targetSlot ...int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	cp := z.Corpses[corpseID]
	if cp == nil {
		w.pushLog(id, "loot", "尸体已经消失或已被清理。")
		return
	}
	if TorusDistSq(a.X, a.Y, cp.X, cp.Y, MapSize) > CorpseInteractRadius*CorpseInteractRadius {
		w.pushLog(id, "loot", "距离尸体过远，请靠近后再摸取。")
		return
	}
	dest := 0
	if len(targetSlot) > 0 && targetSlot[0] >= 2 && targetSlot[0] <= 7 {
		dest = targetSlot[0]
	}
	label := fmt.Sprintf("搜刮「%s」金钱 ￥%d", cp.Name, cp.Money)
	if itemIdx >= 0 {
		if itemIdx >= len(cp.Items) {
			return
		}
		if dest > 0 {
			label = fmt.Sprintf("摸取「%s」→[%d]", cp.Items[itemIdx].Name, dest)
		} else {
			label = fmt.Sprintf("摸取「%s」", cp.Items[itemIdx].Name)
		}
	}
	a.Channel = ChannelState{
		Active:        true,
		Kind:          "loot_corpse",
		Label:         label,
		TotalSec:      0.8,
		LeftSec:       0.8,
		MoveCancels:   true,
		DamageCancels: true,
		CorpseID:      corpseID,
		ItemIdx:       itemIdx,
		TargetSlot:    dest,
	}
}

// PickupGroundItem picks up a specific ground item within ItemPickupRadius.
// targetSlot == 0 inserts into the lowest empty bag slot (2..7) without overwriting slot 7;
// targetSlot == 1 equips weapons directly into weapon slot (returning previous weapon to bag/ground);
// targetSlot in 2..7 puts into that exact slot, dropping any displaced item onto the ground.
func (w *SimWorld) PickupGroundItem(id uint64, itemID uint64, targetSlot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	gi := z.Items[itemID]
	if gi == nil {
		w.pushLog(id, "loot", "该地面物品已被其他人拾走。")
		return
	}
	if TorusDistSq(a.X, a.Y, gi.X, gi.Y, MapSize) > ItemPickupRadius*ItemPickupRadius {
		w.pushLog(id, "loot", fmt.Sprintf("距离「%s」过远，请靠近至 %.1fm 内再拾取。", gi.Item.Name, ItemPickupRadius))
		return
	}

	if targetSlot == 1 {
		if EquipSlotForKind(gi.Item.Kind) != "weapon" {
			w.pushLog(id, "loot", fmt.Sprintf("「%s」不是武器，无法直接拖入 [1] 主武器槽位。", gi.Item.Name))
			return
		}
		delete(z.Items, itemID)
		if a.Equipment == nil {
			a.Equipment = make(map[string]*config.ItemSpec)
		}
		prev := a.Equipment["weapon"]
		copied := gi.Item
		a.Equipment["weapon"] = &copied
		wepKey := w.equippedWeaponKey(a)
		w.resetWeaponRuntimeLocked(a, wepKey)
		if prev != nil && prev.Name != "" && prev.Kind != "WN" {
			if backSlot := w.addBagItemLocked(a, *prev); backSlot > 0 {
				w.pushLog(id, "loot", fmt.Sprintf("直接装备地面武器「%s」，原武器「%s」收入 %d 号位。", copied.Name, prev.Name, backSlot))
				return
			}
			dropID := w.allocID()
			z.Items[dropID] = &GroundItem{ID: dropID, Item: *prev, X: a.X, Y: a.Y, Tier: "ground"}
			w.pushLog(id, "loot", fmt.Sprintf("直接装备地面武器「%s」，原武器「%s」因包裹已满掉落在脚下。", copied.Name, prev.Name))
			return
		}
		w.pushLog(id, "loot", fmt.Sprintf("直接拾取并装备武器「%s」(%s)。", copied.Name, wepKey))
		return
	}

	if targetSlot >= 2 && targetSlot <= 7 {
		delete(z.Items, itemID)
		if existing, hasOld := w.bagSlotPtrLocked(a, targetSlot); hasOld {
			oldItem := *existing
			w.setBagSlotLocked(a, targetSlot, gi.Item)
			dropID := w.allocID()
			z.Items[dropID] = &GroundItem{ID: dropID, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"}
			w.pushLog(id, "loot", fmt.Sprintf("用「%s」替换 %d 号位并将「%s」丢在脚边。", gi.Item.Name, targetSlot, oldItem.Name))
		} else {
			w.setBagSlotLocked(a, targetSlot, gi.Item)
			w.pushLog(id, "loot", fmt.Sprintf("拾取「%s」放入背包 %d 号位。", gi.Item.Name, targetSlot))
		}
		return
	}

	// Smart auto-pickup (targetSlot == 0): only fill empty slot; never overwrite slot 7 when full.
	if slot := w.addBagItemLocked(a, gi.Item); slot > 0 {
		delete(z.Items, itemID)
		w.pushLog(id, "loot", fmt.Sprintf("拾取「%s」放入背包 %d 号位。", gi.Item.Name, slot))
		return
	}
	w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法自动拾取「%s」（请从黄框/附近栏拖至 2~7 号槽位替换）。", gi.Item.Name))
}

// SwapBagSlots moves or swaps items between two fixed backpack slots (2..7).
func (w *SimWorld) SwapBagSlots(id uint64, fromSlot, toSlot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if fromSlot < 2 || fromSlot > 7 || toSlot < 2 || toSlot > 7 || fromSlot == toSlot {
		return
	}
	fromIdx := fromSlot - 2
	toIdx := toSlot - 2
	if fromIdx >= len(a.Inventory) || a.Inventory[fromIdx].Name == "" {
		return
	}
	needLen := maxInt(fromIdx, toIdx) + 1
	for len(a.Inventory) < needLen {
		a.Inventory = append(a.Inventory, config.ItemSpec{})
	}
	fromName := a.Inventory[fromIdx].Name
	toName := a.Inventory[toIdx].Name
	a.Inventory[fromIdx], a.Inventory[toIdx] = a.Inventory[toIdx], a.Inventory[fromIdx]
	trimTrailingEmptyBagSlots(a)
	if toName != "" {
		w.pushLog(id, "loot", fmt.Sprintf("交换背包 [%d]「%s」与 [%d]「%s」。", fromSlot, fromName, toSlot, toName))
	} else {
		w.pushLog(id, "loot", fmt.Sprintf("将「%s」移动至背包 %d 号位。", fromName, toSlot))
	}
}

// DropBagSlot drops the item at bag hotbarSlot (2..7) onto the player's ground position.
func (w *SimWorld) DropBagSlot(id uint64, hotbarSlot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	itemPtr, okSlot := w.bagSlotPtrLocked(a, hotbarSlot)
	if !okSlot {
		return
	}
	dropped := *itemPtr
	w.clearBagSlotLocked(a, hotbarSlot)
	if z := w.zones[a.MapID]; z != nil {
		gid := w.allocID()
		z.Items[gid] = &GroundItem{ID: gid, Item: dropped, X: a.X, Y: a.Y, Tier: "ground"}
	}
	w.pushLog(id, "loot", fmt.Sprintf("已将 [%d]「%s」丢弃至脚边地面。", hotbarSlot, dropped.Name))
}

// CancelChannel aborts any active supply/loot/shop channel.
func (w *SimWorld) CancelChannel(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Channel.Active {
		return
	}
	lbl := a.Channel.Label
	a.Channel = ChannelState{}
	w.pushLog(id, "system", fmt.Sprintf("已取消 %s。", lbl))
}

func (w *SimWorld) finishChannel(a *Actor) {
	ch := a.Channel
	a.Channel = ChannelState{}
	z := w.zones[a.MapID]

	switch ch.Kind {
	case "consume":
		it, okSlot := w.bagSlotPtrLocked(a, ch.Slot)
		if !okSlot {
			return
		}
		switch {
		case strings.HasPrefix(it.Kind, "HH"):
			a.HP = minInt(a.MaxHP, a.HP+it.Effect)
			w.pushLog(a.ID, "loot", fmt.Sprintf("服用「%s」回复 +%d 生命！", it.Name, it.Effect))
		case strings.HasPrefix(it.Kind, "HS"):
			a.SP = minInt(a.MaxSP, a.SP+it.Effect)
			w.pushLog(a.ID, "loot", fmt.Sprintf("饮用「%s」回复 +%d 体力！", it.Name, it.Effect))
		case strings.HasPrefix(it.Kind, "HB") || strings.HasPrefix(it.Kind, "HR"):
			a.HP = minInt(a.MaxHP, a.HP+it.Effect)
			a.SP = minInt(a.MaxSP, a.SP+it.Effect)
			w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」回复 +%d HP / +%d SP！", it.Name, it.Effect, it.Effect))
		case strings.HasPrefix(it.Kind, "P"):
			dmg := maxInt(20, it.Effect/2)
			a.HP = maxInt(1, a.HP-dmg)
			if !strings.Contains(a.Ailments, "p") {
				a.Ailments += "p"
			}
			w.pushLog(a.ID, "combat", fmt.Sprintf("误食毒物「%s」！受到 %d 伤害并陷入中毒！", it.Name, dmg))
		case strings.HasPrefix(it.Kind, "C") || strings.Contains(it.Name, "绷带"):
			if len(a.Injuries) > 0 {
				a.Injuries = a.Injuries[1:]
			} else if len(a.Ailments) > 0 {
				a.Ailments = a.Ailments[1:]
			}
			w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」治愈了一项伤势/异常。", it.Name))
		case strings.HasPrefix(it.Kind, "ME"):
			expGain := int(math.Round(float64(LegacyBaseExp)*2.0*(float64(it.Effect)/10.0))) + w.rng.Intn(6)
			if expGain < 1 {
				expGain = 1
			}
			a.Exp += expGain
			w.pushLog(a.ID, "loot", fmt.Sprintf("服用经验药物「%s」，获得 +%d 经验！", it.Name, expGain))
			w.checkLevelUpLocked(a)
		case strings.HasPrefix(it.Kind, "M"):
			a.BaseAtt += 4
			a.BaseDef += 4
			w.pushLog(a.ID, "loot", fmt.Sprintf("服用强化药「%s」，基础攻防各 +4！", it.Name))
		default:
			return
		}
		if it.Stack > 0 {
			it.Stack--
			if it.Stack == 0 {
				w.clearBagSlotLocked(a, ch.Slot)
			}
		}

	case "buy_shop":
		if z == nil || !z.Meta.IsShop {
			return
		}
		if ch.ItemIdx < 0 || ch.ItemIdx >= len(w.gd.Shops.Items) {
			return
		}
		entry := w.gd.Shops.Items[ch.ItemIdx]
		if a.Money < entry.Price {
			w.pushLog(a.ID, "system", "金钱不足，购买取消。")
			return
		}
		a.Money -= entry.Price
		bought := entry.Item
		if slot := w.addBagItemLocked(a, bought); slot > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("完成购买「%s」(-%d元)，放入背包 %d 号位。", bought.Name, entry.Price, slot))
		} else {
			gid := w.allocID()
			z.Items[gid] = &GroundItem{ID: gid, Item: bought, X: a.X, Y: a.Y, Tier: "ground"}
			w.pushLog(a.ID, "loot", fmt.Sprintf("完成购买「%s」(-%d元)，因包裹满掉落在地面。", bought.Name, entry.Price))
		}

	case "loot_corpse":
		if z == nil {
			return
		}
		cp := z.Corpses[ch.CorpseID]
		if cp == nil {
			return
		}
		if ch.ItemIdx == -1 {
			if cp.Money > 0 {
				a.Money += cp.Money
				w.pushLog(a.ID, "loot", fmt.Sprintf("从「%s」尸体拿取 ￥%d。", cp.Name, cp.Money))
				cp.Money = 0
			}
		} else if ch.ItemIdx >= 0 && ch.ItemIdx < len(cp.Items) {
			item := cp.Items[ch.ItemIdx]
			cp.Items = append(cp.Items[:ch.ItemIdx], cp.Items[ch.ItemIdx+1:]...)
			if ch.TargetSlot >= 2 && ch.TargetSlot <= 7 {
				if existing, hasOld := w.bagSlotPtrLocked(a, ch.TargetSlot); hasOld {
					oldItem := *existing
					w.setBagSlotLocked(a, ch.TargetSlot, item)
					gid := w.allocID()
					z.Items[gid] = &GroundItem{ID: gid, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"}
					w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」替换 %d 号位，「%s」掉落在脚边。", item.Name, ch.TargetSlot, oldItem.Name))
				} else {
					w.setBagSlotLocked(a, ch.TargetSlot, item)
					w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」放入背包 %d 号位。", item.Name, ch.TargetSlot))
				}
			} else if slot := w.addBagItemLocked(a, item); slot > 0 {
				w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」放入背包 %d 号位。", item.Name, slot))
			} else {
				gid := w.allocID()
				z.Items[gid] = &GroundItem{ID: gid, Item: item, X: a.X, Y: a.Y, Tier: "ground"}
				w.pushLog(a.ID, "loot", fmt.Sprintf("包裹已满，「%s」掉落在地面。", item.Name))
			}
		}
		if cp.Money == 0 && len(cp.Items) == 0 {
			delete(z.Corpses, cp.ID)
		}
	}
}

func (w *SimWorld) channelRuleForItem(it config.ItemSpec) (float64, bool, bool, bool) {
	if strings.Contains(it.Name, "绷带") {
		if r, ok := w.gd.Items.Rules["BANDAGE"]; ok && r.ChannelSec > 0 {
			return r.ChannelSec, r.MoveCancels, r.DamageCancels, true
		}
		return 2.2, true, true, true
	}
	for _, prefix := range []string{"HH", "HS", "HB", "HR", "PB", "PH", "PS", "C", "M"} {
		if strings.HasPrefix(it.Kind, prefix) {
			if r, ok := w.gd.Items.Rules[prefix]; ok && r.ChannelSec > 0 {
				return r.ChannelSec, r.MoveCancels, r.DamageCancels, true
			}
			return 0.5, false, true, true
		}
	}
	return 0, false, false, false
}

// StartTeleport begins the 3s + 1s cross-map teleport state machine toward targetMapID.
func (w *SimWorld) StartTeleport(id uint64, targetMapID int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive || w.Match.IsEnded() {
		return
	}
	if a.MapID == targetMapID {
		w.pushLog(id, "system", "你已经处于目标地图中。")
		return
	}
	tz := w.zones[targetMapID]
	if tz == nil {
		w.pushLog(id, "system", "目标地图不在本局 11 图开放列表内。")
		return
	}
	if tz.Meta.Restricted && w.Match.HackLeftSec <= 0 {
		w.pushLog(id, "system", fmt.Sprintf("「%s」已是禁区，禁止传送进入。", tz.Meta.Name))
		return
	}
	if a.TeleportActive {
		w.pushLog(id, "system", "传送正在进行中。")
		return
	}
	const teleportSPCost = 15
	if a.SP < teleportSPCost {
		w.pushLog(id, "system", fmt.Sprintf("体力不足 %d，无法启动跨图传送！", teleportSPCost))
		return
	}
	a.SP -= teleportSPCost
	a.TeleportActive = true
	a.TeleportTargetID = targetMapID
	a.TeleportLeft = 4.0 // 4..3 casting (interruptible), 3..2 transition, 2..1 materialize, 1..0 ghost protection
	a.IsCharging = false
	a.IsStealthing = false
	w.pushLog(id, "system", fmt.Sprintf("消耗 %d 体力开始传送至「%s」（前 1s 移动或受击可打断，全程 3s + 1s 落地虚化保护）...", teleportSPCost, tz.Meta.Name))
}

// ApplyDemoStatus lets players test hover enemy card qualitative states & bandaging right away.
func (w *SimWorld) ApplyDemoStatus(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	if !strings.Contains(a.Injuries, "a") {
		a.Injuries += "a"
	}
	if !strings.Contains(a.Injuries, "f") {
		a.Injuries += "f"
	}
	if !strings.Contains(a.Ailments, "p") {
		a.Ailments += "p"
	}
	for _, b := range w.actors {
		if b.IsBot && b.MapID == a.MapID && b.Alive {
			b.HP = maxInt(20, b.MaxHP*45/100)
			if !strings.Contains(b.Injuries, "h") {
				b.Injuries += "h"
			}
			if !strings.Contains(b.Injuries, "b") {
				b.Injuries += "b"
			}
			if !strings.Contains(b.Ailments, "u") {
				b.Ailments += "u"
			}
		}
	}
	w.pushLog(id, "combat", "测试挂伤：已为自身与当前图 NPC 挂载伤势/异常并压低血线（可鼠标悬停敌人看状态卡，或在右侧菜单包扎）。")
}

// ManualReload starts reloading the WG/WJ magazine when partially empty using compatible ammo in bag.
func (w *SimWorld) ManualReload(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	w.startReloadLocked(a, -1)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
