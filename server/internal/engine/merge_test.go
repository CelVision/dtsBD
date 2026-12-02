package engine

import (
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestAutoMergeOnAcquireAcrossCategories(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorld(gd)
	pID := w.AddPlayer("merger", "f_0.gif", 4)
	a := w.actors[pID]

	w.mu.Lock()
	a.Inventory = make([]config.ItemSpec, 0, 6)
	a.Equipment["weapon"] = &config.ItemSpec{
		TemplateID: "wep_wc_fairy",
		OriginName: "☆仙女棒☆",
		Name:       "☆仙女棒☆",
		Kind:       "WC",
		Effect:     20,
		Stack:      15,
	}
	_ = a.Equipment["weapon"].Compile()

	// Fill all 6 bag slots with distinct mergeable & non-mergeable categories
	bagAmmo := config.ItemSpec{TemplateID: "amm_gb_pistol", OriginName: "手枪子弹", Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 6}
	bagFood := config.ItemSpec{TemplateID: "fod_bread", OriginName: "三明治", Name: "三明治", Kind: "HH", Effect: 40, Stack: 2}
	bagPotion := config.ItemSpec{TemplateID: "med_band", OriginName: "急救绷带", Name: "急救绷带", Kind: "Ca", Effect: 5, Stack: 1}
	bagTrap := config.ItemSpec{TemplateID: "trp_mine", OriginName: "地雷", Name: "地雷", Kind: "TN", Effect: 300, Stack: 2}
	bagBattery := config.ItemSpec{TemplateID: "mat_bat", OriginName: "电池", Name: "电池", Kind: "BE", Effect: 2, Stack: 1}
	bagPC := config.ItemSpec{TemplateID: "dev_pc", OriginName: "移动PC", Name: "移动PC", Kind: "EE", Effect: 5, Stack: 1}
	for _, it := range []config.ItemSpec{bagAmmo, bagFood, bagPotion, bagTrap, bagBattery, bagPC} {
		cp := it.Clone()
		_ = cp.Compile()
		a.Inventory = append(a.Inventory, cp)
	}

	z := w.zones[a.MapID]
	// 1. Matching WC merges directly into equipped weapon [1] even when 6/6 bag is full
	moreWC := a.Equipment["weapon"].Clone()
	moreWC.Stack = 10
	dk, slot, merged, stk := w.acquireItemLocked(a, moreWC)
	if dk != "weapon" || slot != 1 || !merged || stk != 25 || a.Equipment["weapon"].Stack != 25 {
		t.Fatalf("expected finite WC to auto-merge into [1], got dk=%q slot=%d merged=%v stk=%d", dk, slot, merged, stk)
	}

	// 2. Full 6/6 bag still absorbs matching ammo/food/potion/trap/battery via PickupGroundItem(targetSlot=0)
	for _, add := range []struct {
		item     config.ItemSpec
		wantSlot int
		wantStk  int
	}{
		{config.ItemSpec{TemplateID: "amm_gb_pistol", OriginName: "手枪子弹", Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 12}, 2, 18},
		{config.ItemSpec{TemplateID: "fod_bread", OriginName: "三明治", Name: "三明治", Kind: "HH", Effect: 40, Stack: 3}, 3, 5},
		{config.ItemSpec{TemplateID: "med_band", OriginName: "急救绷带", Name: "急救绷带", Kind: "Ca", Effect: 5, Stack: 2}, 4, 3},
		{config.ItemSpec{TemplateID: "trp_mine", OriginName: "地雷", Name: "地雷", Kind: "TN", Effect: 300, Stack: 4}, 5, 6},
		{config.ItemSpec{TemplateID: "mat_bat", OriginName: "电池", Name: "电池", Kind: "BE", Effect: 2, Stack: 2}, 6, 3},
	} {
		gid := w.allocID()
		z.Items[gid] = &GroundItem{ID: gid, Item: add.item.Clone(), X: a.X, Y: a.Y, Tier: "ground"}
		w.mu.Unlock()
		w.PickupGroundItem(pID, gid, 0)
		w.mu.Lock()
		if z.Items[gid] != nil {
			t.Fatalf("expected full-bag matching %q to be picked up & merged, still on ground", add.item.Name)
		}
		if got := a.Inventory[add.wantSlot-2].Stack; got != add.wantStk {
			t.Fatalf("slot [%d] (%s): got stack=%d, want %d", add.wantSlot, add.item.Name, got, add.wantStk)
		}
	}

	// 3. Non-mergeable items (EE device / infinite item / different Effect) do NOT merge or overwrite slot 7
	dupPC := bagPC.Clone()
	gidPC := w.allocID()
	z.Items[gidPC] = &GroundItem{ID: gidPC, Item: dupPC, X: a.X, Y: a.Y, Tier: "ground"}
	w.mu.Unlock()
	w.PickupGroundItem(pID, gidPC, 0)
	w.mu.Lock()
	if z.Items[gidPC] == nil || a.Inventory[5].Stack != 1 {
		t.Fatalf("expected EE device NOT to merge when bag is full, stack=%d onGround=%v", a.Inventory[5].Stack, z.Items[gidPC] != nil)
	}

	// 4. Clean food does NOT silently auto-merge with poisoned food of the same template/effect
	a.Inventory[5] = config.ItemSpec{} // free slot [7]
	trimTrailingEmptyBagSlots(a)
	poisonBread := bagFood.Clone()
	poisonBread.Kind = "PH"
	poisonBread.Meta = "poisoner:999:Tester"
	_ = poisonBread.Compile()
	if dkF, slF, mF, _ := w.acquireItemLocked(a, poisonBread); dkF != "bag" || slF != 7 || mF {
		t.Fatalf("expected poisoned bread NOT to silently auto-merge into clean [3], got dk=%q slot=%d merged=%v", dkF, slF, mF)
	}
	if a.Inventory[1].Kind != "HH" || a.Inventory[1].Stack != 5 {
		t.Fatalf("expected clean food [3] untouched (HH x5), got %+v", a.Inventory[1])
	}
	// 5. Synthesis-only 'X' materials (e.g. 金色方块) must NEVER auto-merge so duplicate-slot recipes still work
	a.Inventory[5] = config.ItemSpec{}
	trimTrailingEmptyBagSlots(a)
	goldCube := config.ItemSpec{TemplateID: "itm_x_04264280", OriginName: "金色方块", Name: "金色方块", Kind: "X", Effect: 1, Stack: 1}
	_ = goldCube.Compile()
	a.Inventory[4] = goldCube.Clone() // slot [6]
	if dkX, slX, mX, _ := w.acquireItemLocked(a, goldCube.Clone()); dkX != "bag" || slX != 7 || mX {
		t.Fatalf("expected 'X' cube NOT to auto-merge into [6], got dk=%q slot=%d merged=%v", dkX, slX, mX)
	}
	if a.Inventory[4].Stack != 1 || a.Inventory[5].Stack != 1 {
		t.Fatalf("expected two separate 'X' stacks (1 and 1) in [6],[7], got %d and %d", a.Inventory[4].Stack, a.Inventory[5].Stack)
	}
	w.mu.Unlock()
	w.SwapBagSlots(pID, 6, 7)
	if a.Inventory[4].Stack != 1 || a.Inventory[5].Stack != 1 {
		t.Fatalf("expected SwapBagSlots on two 'X' cubes to swap instead of merge, got %d and %d", a.Inventory[4].Stack, a.Inventory[5].Stack)
	}
}

func TestManualDragMergeChestBagCorpseWeaponAndPoison(t *testing.T) {
	gd := loadCombatTestData(t)
	w := NewSimWorld(gd)
	pID := w.AddPlayer("drag_tester", "f_0.gif", 4)
	a := w.actors[pID]

	w.mu.Lock()
	a.Inventory = []config.ItemSpec{
		{TemplateID: "amm_gbr_mg", OriginName: "机枪子弹", Name: "机枪子弹", Kind: "GBr", Effect: 1, Stack: 10}, // [2]
		{TemplateID: "fod_cake", OriginName: "蛋糕", Name: "蛋糕", Kind: "HB", Effect: 80, Stack: 2},        // [3]
		{TemplateID: "fod_cake", OriginName: "蛋糕", Name: "蛋糕", Kind: "PB2", Effect: 80, Stack: 1, Meta: "poisoner:2:坏人"}, // [4]
		{TemplateID: "amm_gbr_mg", OriginName: "机枪子弹", Name: "机枪子弹", Kind: "GBr", Effect: 1, Stack: 5},  // [5]
		{TemplateID: "wep_wk_blade", OriginName: "太刀", Name: "太刀", Kind: "WK", Effect: 50, Stack: 20},  // [6]
	}
	for i := range a.Inventory {
		_ = a.Inventory[i].Compile()
	}

	z := w.zones[a.MapID]
	chest := &Chest{
		ID:     7001,
		X:      a.X + 0.5,
		Y:      a.Y,
		Opened: true,
		Items: []config.ItemSpec{
			{TemplateID: "amm_gbr_mg", OriginName: "机枪子弹", Name: "机枪子弹", Kind: "GBr", Effect: 1, Stack: 14},
			{TemplateID: "wep_wk_blade", OriginName: "太刀", Name: "太刀", Kind: "WK", Effect: 50, Stack: 20},
		},
	}
	for i := range chest.Items {
		_ = chest.Items[i].Compile()
	}
	z.Chests = append(z.Chests, chest)
	if z.Corpses == nil {
		z.Corpses = make(map[uint64]*Corpse)
	}
	w.mu.Unlock()

	// 1. Drag bullet stack from chest directly onto bag bullet slot [2] -> merges cleanly (10 + 14 = 24), chest emptied!
	w.LootChestItem(pID, chest.ID, 0, 2)
	if len(chest.Items) != 1 || a.Inventory[0].Stack != 24 {
		t.Fatalf("expected chest ammo dragged onto bag [2] to merge -> 24 without swap-back, inv0=%+v chestLen=%d", a.Inventory[0], len(chest.Items))
	}

	// 2. Dragging WK weapon from chest onto bag [6] (matching WK) must swap-back instead of merging (melee WK cannot merge)!
	w.LootChestItem(pID, chest.ID, 0, 6)
	if a.Inventory[4].Stack != 20 || len(chest.Items) != 1 {
		t.Fatalf("expected WK swap-back with chest instead of merge, inv5=%+v chest=%+v", a.Inventory[4], chest.Items)
	}

	// 3. Bag -> bag SwapBagSlots merges [5] (5 GBr) onto [2] (24 GBr) -> 29 and clears [5]
	w.SwapBagSlots(pID, 5, 2)
	if a.Inventory[0].Stack != 29 || (len(a.Inventory) >= 4 && a.Inventory[3].Name != "") {
		t.Fatalf("expected SwapBagSlots(5->2) to merge into [2]=29 and clear [5], inv=%+v", a.Inventory)
	}

	// 4. Manual drag Poison food [4] onto clean food [3] -> merges count (2+1=3) & infects [3] to PB2!
	w.SwapBagSlots(pID, 4, 3)
	if a.Inventory[1].Stack != 3 || a.Inventory[1].Kind != "PB2" || a.Inventory[1].BehaviorID != config.BehaviorPoisonFood || !strings.Contains(a.Inventory[1].Meta, "poisoner:2:") {
		t.Fatalf("expected poisoned cake dragged onto clean cake [3] to merge & poison whole stack, got %+v", a.Inventory[1])
	}
	if len(a.Inventory) >= 3 && a.Inventory[2].Name != "" {
		t.Fatalf("expected source slot [4] cleared after manual poison merge, inv=%+v", a.Inventory)
	}

	// 5. Corpse loot with targetSlot=2 (matching ammo -> merge without ground drop) and targetSlot=1 (weapon equip)
	w.mu.Lock()
	cp := &Corpse{
		ID:   8001,
		Name: "倒下测试者",
		X:    a.X + 0.4,
		Y:    a.Y,
		TTL:  30,
		Items: []config.ItemSpec{
			{TemplateID: "amm_gbr_mg", OriginName: "机枪子弹", Name: "机枪子弹", Kind: "GBr", Effect: 1, Stack: 6},
			{TemplateID: "wep_wg_qbz95_7af10852", OriginName: "QBZ95", Name: "QBZ95", Kind: "WG", Effect: 90, Stack: 0, Flags: []string{"r", "j"}},
		},
	}
	for i := range cp.Items {
		_ = cp.Items[i].Compile()
	}
	z.Corpses[cp.ID] = cp
	groundCountBefore := len(z.Items)
	w.mu.Unlock()

	w.StartLootCorpse(pID, cp.ID, 0, 2)
	for tick := uint64(1); tick <= 25; tick++ {
		w.Step(tick)
	}
	if a.Inventory[0].Stack != 35 || len(z.Items) != groundCountBefore {
		t.Fatalf("expected corpse ammo dragged to [2] to merge (29+6=35) with no ground drop, stk=%d ground=%d->%d", a.Inventory[0].Stack, groundCountBefore, len(z.Items))
	}

	// 6. Drag corpse weapon onto [1], then drag [2] GBr ammo from ground onto [1] to reload!
	w.StartLootCorpse(pID, cp.ID, 0, 1)
	for tick := uint64(26); tick <= 50; tick++ {
		w.Step(tick)
	}
	if a.Equipment["weapon"].Name != "QBZ95" {
		t.Fatalf("expected corpse weapon dragged to [1] to equip QBZ95, got %+v", a.Equipment["weapon"])
	}

	w.mu.Lock()
	groundGBr := w.allocID()
	z.Items[groundGBr] = &GroundItem{
		ID: groundGBr,
		X:  a.X,
		Y:  a.Y,
		Item: config.ItemSpec{
			TemplateID: "amm_gbr_mg",
			OriginName: "机枪子弹",
			Name:       "机枪子弹",
			Kind:       "GBr",
			Effect:     1,
			Stack:      5,
		},
		Tier: "ground",
	}
	w.mu.Unlock()
	w.PickupGroundItem(pID, groundGBr, 1) // Drop GBr onto [1] weapon -> adds to [2] (35+5=40) & starts reload!
	if a.ReloadLeft <= 0 || a.Inventory[0].Stack != 40 || z.Items[groundGBr] != nil {
		t.Fatalf("expected dragging ground GBr onto [1] to merge to 40 & start reload, reloadLeft=%.2f stk=%d onGround=%v",
			a.ReloadLeft, a.Inventory[0].Stack, z.Items[groundGBr] != nil)
	}
	for tick := uint64(51); tick <= 105; tick++ {
		w.Step(tick)
	}
	if a.MagAmmo != 24 || a.Inventory[0].Stack != 16 {
		t.Fatalf("expected QBZ95 reload complete to 24/24 leaving 16 in [2], got mag=%d bagStk=%d", a.MagAmmo, a.Inventory[0].Stack)
	}
}
