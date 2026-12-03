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
	a.Inventory[idx] = item.Clone()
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
	slot, _ := w.addBagItemLockedWithInfo(a, item)
	return slot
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
	a.RevealedTimer = 0
	a.BushRevealLeft = 0
	a.DeflectLeft = 0
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.ComboStep = 0
	a.ReloadLeft = 0
	a.FireSlowLeft = 0
	a.ReloadAmmoSlot = -1
	a.PendingBurstHits = 0
	a.BurstTimer = 0
	a.IsAtkCharging = false
	a.AtkChargeElapsed = 0
	a.BrickChaseLeft = 0
	a.WfComboToggle = 0
	a.BurstDelivery = ""
	a.BurstWepClass = ""
	a.BurstRangeM = 0
	w.syncActorGunStateLocked(a)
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
	if slot == "weapon" && prev != nil {
		if stk, merged := w.tryAutoMergeEquippedWeaponLocked(a, item); merged {
			w.clearBagSlotLocked(a, hotbarSlot)
			w.pushLog(id, "loot", fmt.Sprintf("将 [%d]「%s」合并至 [1] 主武器（当前数量 %d）。", hotbarSlot, item.Name, stk))
			return
		}
	}
	copied := item.Clone()
	a.Equipment[slot] = &copied

	if prev != nil && prev.Name != "" && !(slot == "weapon" && prev.Kind == "WN") {
		w.setBagSlotLocked(a, hotbarSlot, prev.Clone())
	} else {
		w.clearBagSlotLocked(a, hotbarSlot)
	}

	if slot == "weapon" {
		wepKey := w.equippedWeaponKey(a)
		w.resetWeaponRuntimeLocked(a, wepKey)
		club := w.gd.ClubsByID[a.ClubID]
		if w.isClubWeaponMatched(a) && club != nil {
			w.pushLog(id, "loot", fmt.Sprintf("已装备「%s」（%s），与社团「%s」契合，社团特殊技能与被动已激活。", copied.Name, WeaponKeyLabel(wepKey), club.Name))
		} else if club != nil {
			w.pushLog(id, "system", fmt.Sprintf("已装备「%s」（%s）——与社团「%s」（需%s）不匹配！可使用武器基础攻击，但社团特殊技能与被动已禁用。", copied.Name, WeaponKeyLabel(wepKey), club.Name, WeaponKeyLabel(club.PrimaryWeaponKey)))
		}
		return
	}
	w.pushLog(id, "loot", fmt.Sprintf("已装备「%s」至 %s 槽位。", copied.Name, equipSlotLabel(slot)))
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
	copied := eq.Clone()
	bagSlot := w.addBagItemLocked(a, copied)
	if bagSlot == 0 {
		w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法卸下「%s」！", eq.Name))
		return
	}
	if slot == "weapon" {
		a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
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

// CraftRecipe checks whether all recipe ingredients exist in the player's 2~7 bag
// (applying PHP itemmix_name_proc modifier stripping), consumes them via itemreduce rules,
// and places the result into the first empty slot (or ground if full).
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
		want := config.ProcessMixName(reqName)
		found := false
		for bi, it := range a.Inventory {
			if it.Name == "" || it.Stack == 0 {
				continue
			}
			if !usedBag[bi] && config.ProcessMixName(it.Name) == want {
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

	var slots []int
	for bi, used := range usedBag {
		if used {
			slots = append(slots, bi+2)
		}
	}
	w.finalizeMixConsumeAndGrantLocked(a, slots, config.MixCandidate{
		Type:      "normal",
		RecipeIdx: recipeIdx,
		Class:     rec.Class,
		Stuff:     rec.Stuff,
		Result:    rec.Result.Clone(),
	})
}

// CraftMix evaluates normal, YGO Synchro (同调), and YGO Overlay (超量) crafting over the selected
// 2..7 bag slots. When multiple outputs match the same materials (e.g., Star-8 Synchro or Rank-4 Overlay),
// callers must pass resultTemplateID (or choiceIdx when ambiguous only by name) to pick the output;
// otherwise no materials are consumed and the candidate list is logged cleanly.
func (w *SimWorld) CraftMix(id uint64, bagSlots []int, mixType, resultTemplateID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	if len(bagSlots) < 2 {
		w.pushLog(id, "loot", "合成失败：至少需要选择 2 个背包道具作为素材。")
		return
	}
	seen := make(map[int]bool, len(bagSlots))
	selected := make([]config.ItemSpec, 0, len(bagSlots))
	for _, slotNum := range bagSlots {
		if seen[slotNum] {
			w.pushLog(id, "loot", "合成失败：相同槽位的道具不能重复参与合成。")
			return
		}
		seen[slotNum] = true
		ptr, _ := w.bagSlotPtrLocked(a, slotNum)
		if ptr == nil || ptr.Name == "" || ptr.Stack == 0 {
			w.pushLog(id, "loot", fmt.Sprintf("合成失败：背包 %d 号位不存在有效道具。", slotNum))
			return
		}
		selected = append(selected, *ptr)
	}

	cands := config.EvaluateMix(w.gd, selected)
	if len(cands) == 0 {
		names := make([]string, len(selected))
		for i, it := range selected {
			names[i] = it.Name
		}
		w.pushLog(id, "loot", fmt.Sprintf("「%s」无法进行常规合成、同调或超量召唤。", strings.Join(names, " + ")))
		return
	}

	var filtered []config.MixCandidate
	if resultTemplateID != "" || mixType != "" {
		for _, c := range cands {
			if mixType != "" && c.Type != mixType {
				continue
			}
			if resultTemplateID != "" && c.Result.TemplateID != resultTemplateID {
				continue
			}
			filtered = append(filtered, c)
		}
	} else {
		filtered = cands
	}

	if len(filtered) == 0 {
		w.pushLog(id, "loot", "指定的合成/同调/超量产物不在当前素材的可选结果中。")
		return
	}
	if len(filtered) > 1 {
		// Multiple valid results exist (e.g. multiple Synchro or XYZ monsters for the same star/materials).
		opts := make([]string, 0, len(filtered))
		for _, c := range filtered {
			opts = append(opts, fmt.Sprintf("[%s]%s", config.MixModeLabel(c.Type), c.Result.Name))
		}
		w.pushLog(id, "loot", fmt.Sprintf("当前素材存在 %d 种可选结果，请在合成面板中指定目标：%s", len(filtered), strings.Join(opts, " / ")))
		return
	}

	w.finalizeMixConsumeAndGrantLocked(a, bagSlots, filtered[0])
}

func (w *SimWorld) finalizeMixConsumeAndGrantLocked(a *Actor, bagSlots []int, chosen config.MixCandidate) {
	materialNames := make([]string, 0, len(bagSlots))
	for _, slotNum := range bagSlots {
		idx := slotNum - 2
		if idx < 0 || idx >= len(a.Inventory) {
			continue
		}
		it := &a.Inventory[idx]
		if it.Name == "" {
			continue
		}
		materialNames = append(materialNames, it.Name)
		consumeMixMaterialLocked(it)
	}
	trimTrailingEmptyBagSlots(a)

	res := chosen.Result.Clone()
	_ = res.Compile()
	prefix := "合成成功！"
	switch chosen.Type {
	case "synchro":
		prefix = fmt.Sprintf("同调召唤！[%s] 同调合成", strings.Join(materialNames, " + "))
	case "overlay":
		prefix = fmt.Sprintf("超量召唤！[%s] 超量合成", strings.Join(materialNames, " + "))
	}

	if destKind, slot, merged, totalStk := w.acquireItemLocked(a, res); slot > 0 {
		if chosen.Type == "normal" {
			if destKind == "weapon" {
				w.pushLog(a.ID, "loot", fmt.Sprintf("合成成功！获得「%s」，已自动合并至 [1] 主武器（当前数量 %d）。", res.Name, totalStk))
			} else if merged {
				w.pushLog(a.ID, "loot", fmt.Sprintf("合成成功！获得「%s」，已自动合并至背包 %d 号位（当前数量 %d）。", res.Name, slot, totalStk))
			} else {
				w.pushLog(a.ID, "loot", fmt.Sprintf("合成成功！获得「%s」放入背包 %d 号位。", res.Name, slot))
			}
		} else {
			if destKind == "weapon" {
				w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」（%s｜效 %d）并合并至 [1] 主武器（当前数量 %d）！", prefix, res.Name, res.Kind, res.Effect, totalStk))
			} else if merged {
				w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」（%s｜效 %d）并合并至背包 %d 号位（当前数量 %d）！", prefix, res.Name, res.Kind, res.Effect, slot, totalStk))
			} else {
				w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」（%s｜效 %d）放入背包 %d 号位！", prefix, res.Name, res.Kind, res.Effect, slot))
			}
		}
	} else {
		if z := w.zones[a.MapID]; z != nil {
			gid := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: res, X: a.X, Y: a.Y, Tier: "ground"})
		}
		if chosen.Type == "normal" {
			w.pushLog(a.ID, "loot", fmt.Sprintf("合成成功！「%s」因包裹已满掉落在脚下。", res.Name))
		} else {
			w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」（%s｜效 %d）因包裹已满掉落在脚下！", prefix, res.Name, res.Kind, res.Effect))
		}
	}
}

func consumeMixMaterialLocked(it *config.ItemSpec) {
	if it == nil || it.Name == "" {
		return
	}
	// PHP itemreduce parity: Y|B|C|X|TN|GB|H|P|V|M decrement finite stacks by 1 (∞ or <=1 clears);
	// other kinds (W*/D*/A*) consume the full slot on craft.
	k := it.Kind
	stackConsumable := strings.HasPrefix(k, "TN") || strings.HasPrefix(k, "GB")
	if !stackConsumable && len(k) > 0 {
		switch k[0] {
		case 'Y', 'B', 'C', 'X', 'H', 'P', 'V', 'M':
			stackConsumable = true
		}
	}
	if stackConsumable && it.Stack > 1 {
		it.Stack--
		return
	}
	*it = config.ItemSpec{}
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
// targetSlot == 1 equips weapons (or reloads compatible ammo);
// targetSlot in 2..7 merges compatible stacks or swaps/replaces that exact bag slot on completion; 0 auto-picks/merges.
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
	if TorusDistSq(a.X, a.Y, cp.X, cp.Y, MapSize) > CorpseInteractRadius*CorpseInteractRadius || segmentBlockedByVisionWall(z, a.X, a.Y, cp.X, cp.Y) {
		w.pushLog(id, "loot", "距离尸体过远或隔墙遮挡，请走近后再摸取。")
		return
	}
	dest := 0
	if len(targetSlot) > 0 && (targetSlot[0] == 1 || (targetSlot[0] >= 2 && targetSlot[0] <= 7)) {
		dest = targetSlot[0]
	}
	label := fmt.Sprintf("搜刮「%s」金钱 ￥%d", cp.Name, cp.Money)
	if itemIdx >= 0 {
		if itemIdx >= len(cp.Items) {
			return
		}
		targetItem := cp.Items[itemIdx].Clone()
		_ = targetItem.Compile()
		if dest == 1 {
			if isAmmoKind(targetItem.Kind) {
				if _, valid := w.validateDragReloadToWeaponLocked(a, targetItem); !valid {
					return
				}
			} else if EquipSlotForKind(targetItem.Kind) != "weapon" {
				w.pushLog(id, "loot", fmt.Sprintf("「%s」不是武器或可用弹药，无法放入 [1] 主武器槽位。", targetItem.Name))
				return
			}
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
// targetSlot == 0 auto-merges into matching [1] WC/WD/WF or bag [2..7] stacks before using lowest empty slot;
// targetSlot == 1 equips/merges weapons directly into [1] or loads compatible GB* ammo;
// targetSlot in 2..7 merges compatible stacks into that slot or replaces, dropping displaced item onto ground.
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
	if TorusDistSq(a.X, a.Y, gi.X, gi.Y, MapSize) > ItemPickupRadius*ItemPickupRadius || segmentBlockedByVisionWall(z, a.X, a.Y, gi.X, gi.Y) {
		w.pushLog(id, "loot", fmt.Sprintf("距离「%s」过远或隔墙遮挡，请靠近至 %.1fm 内无遮挡再拾取。", gi.Item.Name, ItemPickupRadius))
		return
	}

	if targetSlot == 1 {
		displaced, okEquip := w.equipOrMergeToWeaponLocked(a, z, gi.Item.Clone(), "直接拾取")
		if !okEquip {
			return
		}
		w.removeGroundItemLocked(z, itemID)
		if displaced != nil {
			dropID := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: *displaced, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("原武器「%s」因包裹已满掉落在脚下。", displaced.Name))
		}
		return
	}

	if targetSlot >= 2 && targetSlot <= 7 {
		picked := gi.Item.Clone()
		_ = picked.Compile()
		w.removeGroundItemLocked(z, itemID)
		if existing, hasOld := w.bagSlotPtrLocked(a, targetSlot); hasOld {
			_ = existing.Compile()
			if okMerge, _ := canMergeItems(existing, &picked, true); okMerge {
				mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(existing, &picked)
				w.pushLog(id, "loot", formatManualMergeLog("拾取", picked.Name, targetSlot, mergedStk, turnedPoison, anyPoison))
				return
			}
			oldItem := existing.Clone()
			w.setBagSlotLocked(a, targetSlot, picked)
			dropID := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("用「%s」替换 %d 号位并将「%s」丢在脚边。", picked.Name, targetSlot, oldItem.Name))
		} else {
			w.setBagSlotLocked(a, targetSlot, picked)
			w.pushLog(id, "loot", fmt.Sprintf("拾取「%s」放入背包 %d 号位。", picked.Name, targetSlot))
		}
		return
	}

	// Smart auto-pickup (targetSlot == 0): auto-merge matching stacks first, else lowest empty slot; never overwrite slot 7 when full.
	if destKind, slot, merged, totalStk := w.acquireItemLocked(a, gi.Item.Clone()); slot > 0 {
		w.removeGroundItemLocked(z, itemID)
		w.pushLog(id, "loot", formatAcquireLog("拾取", gi.Item.Name, destKind, slot, merged, totalStk))
		return
	}
	w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法自动拾取「%s」（请从黄框/附近栏拖至 2~7 号槽位替换）。", gi.Item.Name))
}

// SwapBagSlots moves, merges, or swaps items between two fixed backpack slots (2..7).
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
	_ = a.Inventory[fromIdx].Compile()
	if a.Inventory[toIdx].Name != "" {
		_ = a.Inventory[toIdx].Compile()
		if okMerge, _ := canMergeItems(&a.Inventory[toIdx], &a.Inventory[fromIdx], true); okMerge {
			srcName := a.Inventory[fromIdx].Name
			mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(&a.Inventory[toIdx], &a.Inventory[fromIdx])
			w.clearBagSlotLocked(a, fromSlot)
			w.pushLog(id, "loot", formatManualMergeLog(fmt.Sprintf("将 [%d]", fromSlot), srcName, toSlot, mergedStk, turnedPoison, anyPoison))
			return
		}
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
	dropped := itemPtr.Clone()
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
		case it.BehaviorID == config.BehaviorBandage || strings.HasPrefix(it.Kind, "C") || strings.Contains(it.Name, "绷带"):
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
		bought := entry.Item.Clone()
		_ = bought.Compile()
		if destKind, slot, merged, totalStk := w.acquireItemLocked(a, bought); slot > 0 {
			w.pushLog(a.ID, "loot", formatAcquireLog(fmt.Sprintf("完成购买 (-%d元)", entry.Price), bought.Name, destKind, slot, merged, totalStk))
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
			item := cp.Items[ch.ItemIdx].Clone()
			_ = item.Compile()
			if ch.TargetSlot == 1 {
				displaced, okEquip := w.equipOrMergeToWeaponLocked(a, z, item, "从尸体摸取")
				if okEquip {
					cp.Items = append(cp.Items[:ch.ItemIdx], cp.Items[ch.ItemIdx+1:]...)
					if displaced != nil {
						gid := w.allocID()
						w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: *displaced, X: a.X, Y: a.Y, Tier: "ground"})
						w.pushLog(a.ID, "loot", fmt.Sprintf("原武器「%s」因包裹已满掉落在脚下。", displaced.Name))
					}
				}
			} else if ch.TargetSlot >= 2 && ch.TargetSlot <= 7 {
				cp.Items = append(cp.Items[:ch.ItemIdx], cp.Items[ch.ItemIdx+1:]...)
				if existing, hasOld := w.bagSlotPtrLocked(a, ch.TargetSlot); hasOld {
					_ = existing.Compile()
					if okMerge, _ := canMergeItems(existing, &item, true); okMerge {
						mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(existing, &item)
						w.pushLog(a.ID, "loot", formatManualMergeLog("从尸体摸取", item.Name, ch.TargetSlot, mergedStk, turnedPoison, anyPoison))
					} else {
						oldItem := existing.Clone()
						w.setBagSlotLocked(a, ch.TargetSlot, item)
						gid := w.allocID()
						w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"})
						w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」替换 %d 号位，「%s」掉落在脚边。", item.Name, ch.TargetSlot, oldItem.Name))
					}
				} else {
					w.setBagSlotLocked(a, ch.TargetSlot, item)
					w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」放入背包 %d 号位。", item.Name, ch.TargetSlot))
				}
			} else if destKind, slot, merged, totalStk := w.acquireItemLocked(a, item); slot > 0 {
				cp.Items = append(cp.Items[:ch.ItemIdx], cp.Items[ch.ItemIdx+1:]...)
				w.pushLog(a.ID, "loot", formatAcquireLog("从尸体摸取", item.Name, destKind, slot, merged, totalStk))
			} else {
				cp.Items = append(cp.Items[:ch.ItemIdx], cp.Items[ch.ItemIdx+1:]...)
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
	if it.BehaviorID == config.BehaviorBandage || strings.Contains(it.Name, "绷带") {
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
	if wep.TemplateID != "" {
		for i := range w.gd.SpecialCraft.WepChange {
			cand := &w.gd.SpecialCraft.WepChange[i]
			if cand.FromTemplateID == wep.TemplateID {
				matched = cand
				break
			}
		}
	}
	if matched == nil {
		for i := range w.gd.SpecialCraft.WepChange {
			cand := &w.gd.SpecialCraft.WepChange[i]
			if cand.From == wep.Name {
				matched = cand
				break
			}
		}
	}
	if matched == nil {
		origin := wep.EffectiveOriginName()
		for i := range w.gd.SpecialCraft.WepChange {
			cand := &w.gd.SpecialCraft.WepChange[i]
			if strings.TrimSpace(cand.From) == origin {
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
	res := matched.Result.Clone()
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
	if matched.Reversible {
		w.pushLog(id, "loot", fmt.Sprintf("多重变换：「%s」切换为「%s」（%s｜效 %d｜耐 %s）！", oldName, wep.Name, wep.Kind, wep.Effect, durText))
	} else {
		w.pushLog(id, "loot", fmt.Sprintf("不可逆素材化：「%s」已转换为「%s」（%s｜效 %d｜耐 %s｜可用于超量/合成素材，不可逆转回原卡）！", oldName, wep.Name, wep.Kind, wep.Effect, durText))
	}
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

	songKey := ""
	if acc.Params != nil && acc.Params.SongKey != "" {
		songKey = acc.Params.SongKey
	} else {
		switch {
		case strings.Contains(songName, "Alicemagic"):
			songKey = "alicemagic"
		case strings.Contains(songName, "Crow Song"):
			songKey = "crow_song"
		case strings.Contains(songName, "恋歌"):
			songKey = "koika"
		}
	}

	switch songKey {
	case "alicemagic":
		w.pushLog(id, "combat", "♪你说过在哭泣之后应该可以破涕而笑♪ 同图友军与自身基础防御 +30！")
		for _, other := range w.actors {
			if other.Alive && other.MapID == a.MapID && (!other.IsBot || areTeammates(a, other)) {
				other.BaseDef += 30
				if other.ID != a.ID && !other.IsBot {
					w.pushLog(other.ID, "combat", fmt.Sprintf("听到了「%s」唱响的《Alicemagic》，基础防御 +30！", a.Name))
				}
			}
		}
	case "crow_song":
		w.pushLog(id, "combat", "♪从这里找一条路，找到逃离的生路♪ 同图友军与自身基础攻击 +30！")
		for _, other := range w.actors {
			if other.Alive && other.MapID == a.MapID && (!other.IsBot || areTeammates(a, other)) {
				other.BaseAtt += 30
				if other.ID != a.ID && !other.IsBot {
					w.pushLog(other.ID, "combat", fmt.Sprintf("听到了「%s」唱响的《Crow Song》，基础攻击 +30！", a.Name))
				}
			}
		}
	case "koika":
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
