package engine

import (
	"fmt"
	"strconv"
	"strings"

	"dts2d/internal/config"
)

func isFoodSupplyKind(kind string) bool {
	return strings.HasPrefix(kind, "HH") ||
		strings.HasPrefix(kind, "HS") ||
		strings.HasPrefix(kind, "HB") ||
		strings.HasPrefix(kind, "HR")
}

func isPoisonFoodKind(kind string) bool {
	return kind == "P" ||
		strings.HasPrefix(kind, "PH") ||
		strings.HasPrefix(kind, "PS") ||
		strings.HasPrefix(kind, "PB") ||
		strings.HasPrefix(kind, "PR") ||
		strings.HasPrefix(kind, "PM")
}

func isAutoWeaponMergeKind(kind string) bool {
	return strings.HasPrefix(kind, "WC") ||
		strings.HasPrefix(kind, "WD") ||
		strings.HasPrefix(kind, "WF")
}

// mergeFamilyForItem classifies items that support stack merging (matching PHPDTS itemget/itemmerge):
//   - "food": HP/SP/Both/Full food supplies (HH/HS/HB/HR) and poisoned food variants (P/PH/PS/PB/PR/PM)
//   - "normal": finite stack weapons (WC/WD/WF), ammo (GA/GB*), traps (TN*),
//     consumables/books/batteries/special utilities (C/M/V/B/Y/HM/HT)
//
// Synthesis-only materials ('X', e.g. 金色方块/绿色方块), infinite items (Stack <= 0),
// and equipment/devices with independent state return "".
func mergeFamilyForItem(it *config.ItemSpec) string {
	if it == nil || strings.TrimSpace(it.Name) == "" || it.Stack <= 0 {
		return ""
	}
	if it.BehaviorID == config.BehaviorDeferredStory {
		return ""
	}
	k := it.Kind
	if isFoodSupplyKind(k) || isPoisonFoodKind(k) {
		return "food"
	}
	if strings.HasPrefix(k, "HM") ||
		strings.HasPrefix(k, "HT") ||
		isAutoWeaponMergeKind(k) ||
		strings.HasPrefix(k, "GA") ||
		strings.HasPrefix(k, "GB") ||
		strings.HasPrefix(k, "TN") {
		return "normal"
	}
	if len(k) > 0 {
		switch k[0] {
		case 'C', 'M', 'V', 'B', 'Y':
			return "normal"
		}
	}
	return ""
}

func flagsEqualUnordered(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	counts := make(map[string]int, len(a))
	for _, tok := range a {
		counts[tok]++
	}
	for _, tok := range b {
		n := counts[tok]
		if n <= 0 {
			return false
		}
		if n == 1 {
			delete(counts, tok)
		} else {
			counts[tok] = n - 1
		}
	}
	return len(counts) == 0
}

func sameMergeIdentity(dst, src *config.ItemSpec) bool {
	if dst.TemplateID != "" && src.TemplateID != "" && dst.TemplateID != src.TemplateID {
		return false
	}
	return dst.Name == src.Name && dst.EffectiveOriginName() == src.EffectiveOriginName()
}

// canMergeItems reports whether src can be stacked onto dst.
// When allowPoisonMix is false (auto-merge paths), clean food never silently merges with poisoned food.
// When allowPoisonMix is true (manual drag-merge), clean food and poisoned food of the same template/effect
// merge and infect the combined stack.
func canMergeItems(dst, src *config.ItemSpec, allowPoisonMix bool) (ok bool, willInfectCleanDst bool) {
	if dst == nil || src == nil {
		return false, false
	}
	f1 := mergeFamilyForItem(dst)
	f2 := mergeFamilyForItem(src)
	if f1 == "" || f1 != f2 {
		return false, false
	}
	if !sameMergeIdentity(dst, src) {
		return false, false
	}
	if dst.Effect != src.Effect || dst.EnhanceLv != src.EnhanceLv || !flagsEqualUnordered(dst.Flags, src.Flags) {
		return false, false
	}
	if f1 == "food" {
		pDst := isPoisonFoodKind(dst.Kind)
		pSrc := isPoisonFoodKind(src.Kind)
		if !pDst && !pSrc {
			return dst.Kind == src.Kind && dst.Meta == src.Meta, false
		}
		if !allowPoisonMix {
			return pDst && pSrc && dst.Kind == src.Kind && dst.Meta == src.Meta, false
		}
		return true, !pDst && pSrc
	}
	return dst.Kind == src.Kind && dst.Meta == src.Meta && dst.WeaponClass == src.WeaponClass, false
}

func parsePoisonFoodKind(kind string) (subkind string, tier int) {
	if len(kind) < 2 {
		return "", 0
	}
	rem := kind[1:]
	if rem[0] >= 'A' && rem[0] <= 'Z' {
		subkind = rem[:1]
		rem = rem[1:]
	}
	if rem != "" {
		tier, _ = strconv.Atoi(rem)
	}
	return subkind, tier
}

func mergedPoisonKindAndMeta(dst, src *config.ItemSpec) (string, string) {
	subDst, tierDst := parsePoisonFoodKind(dst.Kind)
	subSrc, tierSrc := parsePoisonFoodKind(src.Kind)
	sub := subDst
	if sub == "" {
		sub = subSrc
	}
	tier := maxInt(tierDst, tierSrc)
	resKind := "P" + sub
	if tier > 0 {
		resKind += strconv.Itoa(tier)
	}
	meta := dst.Meta
	if meta == "" {
		meta = src.Meta
	}
	return resKind, meta
}

func mergeIntoItemLocked(dst, src *config.ItemSpec) (mergedStack int, targetTurnedPoison bool, anyPoison bool) {
	if dst == nil || src == nil {
		return 0, false, false
	}
	wasClean := isFoodSupplyKind(dst.Kind)
	dst.Stack += src.Stack
	if isPoisonFoodKind(dst.Kind) || isPoisonFoodKind(src.Kind) {
		anyPoison = true
		dst.Kind, dst.Meta = mergedPoisonKindAndMeta(dst, src)
		_ = dst.Compile()
		targetTurnedPoison = wasClean
	}
	return dst.Stack, targetTurnedPoison, anyPoison
}

func (w *SimWorld) tryAutoMergeEquippedWeaponLocked(a *Actor, item config.ItemSpec) (int, bool) {
	if a == nil || a.Equipment == nil || !isAutoWeaponMergeKind(item.Kind) {
		return 0, false
	}
	wep := a.Equipment["weapon"]
	if wep == nil {
		return 0, false
	}
	_ = wep.Compile()
	_ = item.Compile()
	if ok, _ := canMergeItems(wep, &item, false); !ok {
		return 0, false
	}
	mergedStack, _, _ := mergeIntoItemLocked(wep, &item)
	return mergedStack, true
}

func (w *SimWorld) addBagItemLockedWithInfo(a *Actor, item config.ItemSpec) (slot int, merged bool) {
	if a == nil {
		return 0, false
	}
	_ = item.Compile()
	for i := 0; i < len(a.Inventory) && i < 6; i++ {
		if a.Inventory[i].Name == "" {
			continue
		}
		_ = a.Inventory[i].Compile()
		if ok, _ := canMergeItems(&a.Inventory[i], &item, false); ok {
			mergeIntoItemLocked(&a.Inventory[i], &item)
			return i + 2, true
		}
	}
	idx := w.firstEmptyBagIndex(a)
	if idx < 0 {
		return 0, false
	}
	w.setBagSlotLocked(a, idx+2, item)
	return idx + 2, false
}

// acquireItemLocked performs PHPDTS-style auto-merge acquisition:
// 1. Finite WC/WD/WF matching the equipped [1] weapon merges directly into [1].
// 2. Otherwise, any compatible finite stack already in bag [2..7] absorbs the item (even when full).
// 3. Otherwise, the item occupies the lowest empty bag slot [2..7] (or fails with slot=0 if full).
func (w *SimWorld) acquireItemLocked(a *Actor, item config.ItemSpec) (targetKind string, slot int, merged bool, totalStack int) {
	_ = item.Compile()
	if stk, ok := w.tryAutoMergeEquippedWeaponLocked(a, item); ok {
		return "weapon", 1, true, stk
	}
	bagSlot, bagMerged := w.addBagItemLockedWithInfo(a, item)
	if bagSlot == 0 {
		return "", 0, false, 0
	}
	return "bag", bagSlot, bagMerged, a.Inventory[bagSlot-2].Stack
}

func formatAcquireLog(sourceDesc, itemName string, targetKind string, slot int, merged bool, totalStack int) string {
	if targetKind == "weapon" {
		return fmt.Sprintf("%s「%s」，已自动合并至 [1] 主武器（当前数量 %d）。", sourceDesc, itemName, totalStack)
	}
	if merged {
		return fmt.Sprintf("%s「%s」，已自动合并至背包 %d 号位（当前数量 %d）。", sourceDesc, itemName, slot, totalStack)
	}
	return fmt.Sprintf("%s「%s」放入背包 %d 号位。", sourceDesc, itemName, slot)
}

func formatManualMergeLog(srcDesc, itemName string, targetSlot, mergedStack int, turnedPoison, anyPoison bool) string {
	if turnedPoison {
		return fmt.Sprintf("%s「%s」已与 %d 号位合并（数量 %d）——⚠️ 混入毒物后整组已变为毒食！", srcDesc, itemName, targetSlot, mergedStack)
	}
	if anyPoison {
		return fmt.Sprintf("%s「%s」已合并至 %d 号位（毒食数量 %d）。", srcDesc, itemName, targetSlot, mergedStack)
	}
	return fmt.Sprintf("%s「%s」已合并至 %d 号位（当前数量 %d）。", srcDesc, itemName, targetSlot, mergedStack)
}

func (w *SimWorld) validateDragReloadToWeaponLocked(a *Actor, item config.ItemSpec) (GunAmmoRule, bool) {
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun {
		wepName := "空手"
		if wep != nil && wep.Name != "" {
			wepName = wep.Name
		}
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」不是枪械，无法将弹药「%s」直接装入 [1]。", wepName, item.Name))
		return rule, false
	}
	if !rule.CanReload {
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」带有【一发】属性，不能装填弹药。", wep.Name))
		return rule, false
	}
	if a.ReloadLeft > 0 {
		w.pushLog(a.ID, "combat", "正在换弹中，请稍候。")
		return rule, false
	}
	w.syncActorGunStateLocked(a)
	if a.MagAmmo >= rule.ReloadCap {
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」当前弹药已满 (%d/%d)，请先拖入背包 [2~7] 槽位。", wep.Name, a.MagAmmo, rule.ReloadCap))
		return rule, false
	}
	if item.Kind != rule.AllowedKind {
		w.pushLog(a.ID, "combat", fmt.Sprintf("枪械类型和弹药类型不匹配：「%s」需要 %s，不能装填「%s」(%s)。", wep.Name, rule.AllowedLabel, item.Name, item.Kind))
		return rule, false
	}
	return rule, true
}

// equipOrMergeToWeaponLocked handles dropping a weapon (W*) or ammo (GB*) onto slot [1].
// Returns (consumedFromSource, displacedPrevWeapon, ok). When ok is false the source item was NOT consumed.
func (w *SimWorld) equipOrMergeToWeaponLocked(a *Actor, z *MapZone, item config.ItemSpec, sourceDesc string) (displaced *config.ItemSpec, ok bool) {
	_ = item.Compile()
	if isAmmoKind(item.Kind) {
		if _, valid := w.validateDragReloadToWeaponLocked(a, item); !valid {
			return nil, false
		}
		slot, merged := w.addBagItemLockedWithInfo(a, item)
		if slot == 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("包裹已满，无法收入「%s」并装弹（请先拖入 2~7 号位替换）。", item.Name))
			return nil, false
		}
		totalStk := a.Inventory[slot-2].Stack
		if merged {
			w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」已并入 %d 号位（数量 %d）并开始装弹。", sourceDesc, item.Name, slot, totalStk))
		} else {
			w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」放入 %d 号位并开始装弹。", sourceDesc, item.Name, slot))
		}
		w.startReloadLocked(a, slot-2)
		return nil, true
	}

	if EquipSlotForKind(item.Kind) != "weapon" {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」不是武器或可用弹药，无法放入 [1] 主武器槽位。", item.Name))
		return nil, false
	}

	if stk, merged := w.tryAutoMergeEquippedWeaponLocked(a, item); merged {
		w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」已合并至 [1] 主武器（当前数量 %d）。", sourceDesc, item.Name, stk))
		return nil, true
	}

	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	prev := a.Equipment["weapon"]
	copied := item.Clone()
	a.Equipment["weapon"] = &copied
	wepKey := w.equippedWeaponKey(a)
	w.resetWeaponRuntimeLocked(a, wepKey)

	if prev != nil && prev.Name != "" && prev.Kind != "WN" {
		prevCopy := prev.Clone()
		if backSlot := w.addBagItemLocked(a, prevCopy); backSlot > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("%s并装备「%s」，原武器「%s」收入 %d 号位。", sourceDesc, copied.Name, prevCopy.Name, backSlot))
			return nil, true
		}
		return &prevCopy, true
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("%s并装备「%s」(%s)。", sourceDesc, copied.Name, wepKey))
	return nil, true
}
