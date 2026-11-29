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
			w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: res, X: a.X, Y: a.Y, Tier: "ground"})
		}
		w.pushLog(id, "loot", fmt.Sprintf("合成成功！「%s」因包裹已满掉落在脚下。", res.Name))
	}
}

// UpgradeSkill is implemented in skills.go alongside UseSkill for the full 6-club skill tree.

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
	if w.Mode != "demo" && z.Meta.Restricted && !w.Match.Hacked && w.Match.HackLeftSec <= 0 {
		w.pushLog(id, "system", "当前商店区域已被禁区封锁，请先使用「移动PC」解除禁区！")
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
		w.removeGroundItemLocked(z, itemID)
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
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: *prev, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("直接装备地面武器「%s」，原武器「%s」因包裹已满掉落在脚下。", copied.Name, prev.Name))
			return
		}
		w.pushLog(id, "loot", fmt.Sprintf("直接拾取并装备武器「%s」(%s)。", copied.Name, wepKey))
		return
	}

	if targetSlot >= 2 && targetSlot <= 7 {
		w.removeGroundItemLocked(z, itemID)
		if existing, hasOld := w.bagSlotPtrLocked(a, targetSlot); hasOld {
			oldItem := *existing
			w.setBagSlotLocked(a, targetSlot, gi.Item)
			dropID := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("用「%s」替换 %d 号位并将「%s」丢在脚边。", gi.Item.Name, targetSlot, oldItem.Name))
		} else {
			w.setBagSlotLocked(a, targetSlot, gi.Item)
			w.pushLog(id, "loot", fmt.Sprintf("拾取「%s」放入背包 %d 号位。", gi.Item.Name, targetSlot))
		}
		return
	}

	// Smart auto-pickup (targetSlot == 0): only fill empty slot; never overwrite slot 7 when full.
	if slot := w.addBagItemLocked(a, gi.Item); slot > 0 {
		w.removeGroundItemLocked(z, itemID)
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
		w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: dropped, X: a.X, Y: a.Y, Tier: "ground"})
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
		_ = it.Compile()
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
			dmg := maxInt(20, it.Effect)
			a.HP = maxInt(0, a.HP-dmg)
			if !strings.Contains(a.Ailments, "p") {
				a.Ailments += "p"
			}
			poisoner := ""
			if strings.HasPrefix(it.Meta, "poisoner:") {
				parts := strings.SplitN(it.Meta, ":", 3)
				if len(parts) == 3 && parts[2] != "" {
					poisoner = parts[2]
				}
			}
			if poisoner != "" {
				w.pushLog(a.ID, "combat", fmt.Sprintf("糟了！「%s」中被「%s」掺入了毒药，受到 %d 伤害并陷入中毒！", it.Name, poisoner, dmg))
			} else {
				w.pushLog(a.ID, "combat", fmt.Sprintf("误食毒物「%s」！受到 %d 伤害并陷入中毒！", it.Name, dmg))
			}
			if a.HP <= 0 {
				a.Alive = false
				if a.Player != nil {
					a.Player.Eliminated = true
				}
				w.spawnCorpseLocked(a)
				w.broadcastGlobalLog("broadcast", fmt.Sprintf("【战况快报】「%s」误食剧毒补给「%s」毒发身亡！", a.Name, it.Name))
				w.recountPlayersLocked()
			}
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
		case w.applyDiminishingStatOrBookLocked(a, it):
			// Handled inside applyDiminishingStatOrBookLocked (MA/MD/MH/MS/MV & VP/VK/VG/VC/VD/VF/VV)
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
		if z == nil || !z.Meta.IsShop || (w.Mode != "demo" && z.Meta.Restricted && !w.Match.Hacked && w.Match.HackLeftSec <= 0) {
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
		_ = bought.Compile()
		if slot := w.addBagItemLocked(a, bought); slot > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("完成购买「%s」(-%d元)，放入背包 %d 号位。", bought.Name, entry.Price, slot))
		} else {
			gid := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: bought, X: a.X, Y: a.Y, Tier: "ground"})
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
					w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"})
					w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」替换 %d 号位，「%s」掉落在脚边。", item.Name, ch.TargetSlot, oldItem.Name))
				} else {
					w.setBagSlotLocked(a, ch.TargetSlot, item)
					w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」放入背包 %d 号位。", item.Name, ch.TargetSlot))
				}
			} else if slot := w.addBagItemLocked(a, item); slot > 0 {
				w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」放入背包 %d 号位。", item.Name, slot))
			} else {
				gid := w.allocID()
				w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: item, X: a.X, Y: a.Y, Tier: "ground"})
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
	for _, prefix := range []string{"HH", "HS", "HB", "HR", "PB", "PH", "PS", "PR", "P", "C", "M", "VP", "VK", "VG", "VC", "VD", "VF", "VV"} {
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
	if tz.Meta.Restricted && !w.Match.Hacked && w.Match.HackLeftSec <= 0 {
		w.pushLog(id, "system", fmt.Sprintf("「%s」已是禁区，禁止传送进入（可使用移动PC解除封锁）。", tz.Meta.Name))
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

// SwapWeaponMode transforms a 'j' (多重) flagged weapon in either equipped slot 1 (slot<=1)
// or bag slots 2..7 according to w.gd.SpecialCraft.WepChange.
func (w *SimWorld) SwapWeaponMode(id uint64, slot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	var wep *config.ItemSpec
	isEquipped := slot <= 1
	if isEquipped {
		if a.Equipment != nil {
			wep = a.Equipment["weapon"]
		}
	} else {
		wep, _ = w.bagSlotPtrLocked(a, slot)
	}
	if wep == nil || wep.Name == "" || wep.Kind == "WN" || !strings.HasPrefix(wep.Kind, "W") {
		w.pushLog(id, "loot", "未指定可切换形态的有效武器。")
		return
	}
	_ = wep.Compile()
	if !hasFlagToken(wep.Flags, "j") {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」不具备「多重(j)」词条，不能变换武器形态。", wep.Name))
		return
	}

	var matched *config.WepChangeRecipe
	for i := range w.gd.SpecialCraft.WepChange {
		cand := &w.gd.SpecialCraft.WepChange[i]
		if cand.From == wep.Name {
			matched = cand
			break
		}
	}
	if matched == nil {
		trimmed := strings.TrimSpace(wep.Name)
		for i := range w.gd.SpecialCraft.WepChange {
			cand := &w.gd.SpecialCraft.WepChange[i]
			if strings.TrimSpace(cand.From) == trimmed {
				matched = cand
				break
			}
		}
	}
	if matched == nil {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」由于改造或其他原因，无法继续变换形态。", wep.Name))
		return
	}

	oldName := wep.Name
	res := matched.Result
	res.Name = strings.TrimSpace(res.Name)
	_ = res.Compile()
	*wep = res
	if isEquipped {
		w.resetWeaponRuntimeLocked(a, w.equippedWeaponKey(a))
	}
	durText := "∞"
	if wep.Stack >= 0 {
		durText = fmt.Sprintf("%d", wep.Stack)
	}
	w.pushLog(id, "loot", fmt.Sprintf("多重变换：「%s」切换为「%s」（%s｜效 %d｜耐 %s）！", oldName, wep.Name, wep.Kind, wep.Effect, durText))
}

// Sing performs the currently equipped 'ss' lyric card song using SS (歌魂).
func (w *SimWorld) Sing(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive || w.Match.IsEnded() {
		return
	}
	var acc *config.ItemSpec
	if a.Equipment != nil {
		acc = a.Equipment["accessory"]
	}
	if acc == nil || acc.Name == "" || !strings.HasPrefix(acc.Kind, "ss") {
		w.pushLog(id, "system", "请先在饰物栏装备「歌词卡片 (ss)」后再进行歌唱！")
		return
	}
	if a.SingCD > 0 {
		w.pushLog(id, "system", fmt.Sprintf("歌喉休整中，还需要 %.1fs 才能再次歌唱。", a.SingCD))
		return
	}
	cost := maxInt(1, acc.Effect)
	if a.SS < cost {
		w.pushLog(id, "system", fmt.Sprintf("需要 %d 点歌魂才能唱响「%s」（当前 %d/%d）！可使用歌魂恢复/上限道具补充。", cost, acc.Name, a.SS, a.MaxSS))
		return
	}
	a.SS -= cost
	a.SingCD = 12.0

	z := w.zones[a.MapID]
	mapName := "未知区域"
	if z != nil {
		mapName = z.Meta.Name
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "song", X: a.X, Y: a.Y, TTL: 2.8})
		z.Slashes = append(z.Slashes, SlashFX{ID: w.allocID(), OwnerID: a.ID, Kind: "song_ring", X: a.X, Y: a.Y, RadiusM: 7.5, ArcDeg: 360, TTL: 0.75})
	}
	songName := strings.Trim(strings.TrimSpace(acc.Name), "【】")
	w.pushLog(id, "combat", fmt.Sprintf("消耗 %d 点歌魂，唱响了「%s」（剩余 %d/%d，已向周围传播声纹）！", cost, songName, a.SS, a.MaxSS))

	switch {
	case strings.Contains(songName, "Alicemagic"):
		w.pushLog(id, "combat", "♪你说过在哭泣之后应该可以破涕而笑♪ 同图友军与自身基础防御 +30！")
		for _, other := range w.actors {
			if other.Alive && other.MapID == a.MapID && (!other.IsBot || areTeammates(a, other)) {
				other.BaseDef += 30
				if other.ID != a.ID && !other.IsBot {
					w.pushLog(other.ID, "combat", fmt.Sprintf("听到了「%s」唱响的《Alicemagic》，基础防御 +30！", a.Name))
				}
			}
		}
	case strings.Contains(songName, "Crow Song"):
		w.pushLog(id, "combat", "♪从这里找一条路，找到逃离的生路♪ 同图友军与自身基础攻击 +30！")
		for _, other := range w.actors {
			if other.Alive && other.MapID == a.MapID && (!other.IsBot || areTeammates(a, other)) {
				other.BaseAtt += 30
				if other.ID != a.ID && !other.IsBot {
					w.pushLog(other.ID, "combat", fmt.Sprintf("听到了「%s」唱响的《Crow Song》，基础攻击 +30！", a.Name))
				}
			}
		}
	case strings.Contains(songName, "恋歌"):
		a.MaxSS += 20
		a.SS += 20
		a.RP = maxInt(0, a.RP-50)
		w.pushLog(id, "combat", fmt.Sprintf("♪la la la la♪ 歌魂上限与当前歌魂 +20（当前 %d/%d），RP -50（当前 %d）！", a.SS, a.MaxSS, a.RP))
	default:
		a.SP = minInt(a.MaxSP, a.SP+45)
		a.BaseAtt += 10
		a.BaseDef += 10
		w.pushLog(id, "combat", fmt.Sprintf("♪熟悉的旋律♪ 体力恢复 +45，基础攻防各 +10！"))
	}
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【歌声回响】%s 的「%s」传来了「%s」的歌声——《%s》！", mapName, a.Name, songName, songName))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
