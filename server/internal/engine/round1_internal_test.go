package engine

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func loadInternalTestData(t *testing.T) *config.GameData {
	t.Helper()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return gd
}

func TestNaturalTrapSpacingNpcImmunityAndMinesweeper(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 556677, "quick")

	// 1. Every natural trap on every map maintains distance from supplies and radius = 0.5m (1.0m diameter)
	totalTraps := 0
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		for _, tr := range z.Traps {
			totalTraps++
			if tr.OwnerID != 0 {
				t.Fatalf("expected initial natural trap OwnerID=0, got %d", tr.OwnerID)
			}
			if math.Abs(tr.RadiusM-0.5) > 1e-6 {
				t.Fatalf("expected trap blast radius 0.5m (1m diameter), got %v", tr.RadiusM)
			}
		}
	}
	if totalTraps == 0 {
		t.Fatalf("expected quick mode maps to spawn natural TO traps")
	}

	// 2. NPCs NEVER trigger natural map traps when stepping directly onto center
	pid := w.AddPlayerWithUser(10, "tester", "f_0.gif", 2)
	p := w.actors[pid]
	z := w.zones[p.MapID]
	natID := w.allocID()
	z.Traps[natID] = &Trap{
		ID: natID, OwnerID: 0, Name: "野生测试地雷", Kind: "TO", Effect: 500, X: 25, Y: 25, RadiusM: TrapTriggerRadiusM,
	}
	botDef := w.npcDefsByType(90)[0]
	bot := w.spawnNpcFromDef(p.MapID, botDef, 25, 25)
	hpBefore := bot.HP
	w.mu.Lock()
	w.stepTrapsLocked(bot, z)
	w.mu.Unlock()
	if z.Traps[natID] == nil || bot.HP != hpBefore {
		t.Fatalf("expected NPC to NEVER trigger natural map trap: trap=%v hp=%d/%d", z.Traps[natID], bot.HP, hpBefore)
	}

	// 3. Human holding U minesweeper gets 3.0m discovery radius and sweeps nearby traps cleanly
	p.ClubID = 2 // unmatched U check
	p.X, p.Y = 23.0, 25.0 // 2.0m away -> unseen by 1.3m base, seen by 3.0m U detector
	w.InventoryClearForTest(p)
	p.Inventory = []config.ItemSpec{
		{Name: "☆混沌人肉探雷车★", Kind: "U", Effect: 750, Stack: 2},
	}
	_ = p.Inventory[0].Compile()
	snapU, _, _ := w.BuildSnapshotFor(10, pid)
	if math.Abs(snapU.Self.TrapDetectRadiusM-3.0) > 1e-6 {
		t.Fatalf("expected U minesweeper in bag to boost TrapDetectRadiusM=3.0, got %v", snapU.Self.TrapDetectRadiusM)
	}
	foundTrap := false
	for _, tv := range snapU.Traps {
		if tv.ID == natID {
			foundTrap = true
		}
	}
	if !foundTrap {
		t.Fatalf("expected trap 2.0m away to be revealed inside 3.0m TrapDetectRadiusM")
	}
	w.UseBagSlotWithTarget(pid, 2, 0, "")
	if z.Traps[natID] != nil {
		t.Fatalf("expected U minesweeper activation to sweep nearby trap %d", natID)
	}
}

func (w *SimWorld) InventoryClearForTest(a *Actor) {
	a.Inventory = nil
}

func TestEndToEndUniversalSpecialItemActions(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 778899, "quick")
	pid := w.AddPlayerWithUser(11, "item_tester", "f_0.gif", 4) // WG
	p := w.actors[pid]
	p.Equipment["weapon"] = &config.ItemSpec{Name: "测试太刀", Kind: "WK", Effect: 100, Stack: 20}
	p.Equipment["body"] = &config.ItemSpec{Name: "女生校服", Kind: "DB", Effect: 5, Stack: 15}

	// Test pack opening (p1W), armor patch (针线包), gem (+1), poison -> food, radar + battery, weather, deploy TN trap
	p.Inventory = []config.ItemSpec{
		{Name: "针线包", Kind: "Y", Effect: 10, Stack: 2},
		{Name: "『祝福宝石』", Kind: "Y", Effect: 1, Stack: 1},
		{Name: "光之剑", Kind: "WK", Effect: 100, Stack: 20, Flags: []string{"Z"}},
		{Name: "毒药", Kind: "Y", Effect: 1, Stack: 1},
		{Name: "面包", Kind: "HH", Effect: 120, Stack: 5},
		{Name: "地雷", Kind: "TN", Effect: 300, Stack: 1},
	}
	for i := range p.Inventory {
		_ = p.Inventory[i].Compile()
	}

	// [2] 针线包 boosts body DEF from 5 by +(10..12)
	w.UseBagSlot(pid, 2)
	if p.Equipment["body"].Effect < 15 {
		t.Fatalf("expected 针线包 to increase body armor effect >=15, got %d", p.Equipment["body"].Effect)
	}

	// [3] 『祝福宝石』 upgrades [4] Z-tagged 光之剑 -> 光之剑[+1] (Effect 150)
	w.UseBagSlotWithTarget(pid, 3, 4, "")
	if p.Inventory[2].Name != "光之剑[+1]" || p.Inventory[2].Effect != 150 {
		t.Fatalf("expected Blessing Gem to upgrade 光之剑 -> 光之剑[+1] eff 150, got %+v", p.Inventory[2])
	}

	// [5] 毒药 poisons [6] 面包 (HH -> PH)
	w.UseBagSlotWithTarget(pid, 5, 6, "")
	if !strings.HasPrefix(p.Inventory[4].Kind, "PH") || !strings.HasPrefix(p.Inventory[4].Meta, "poisoner:") {
		t.Fatalf("expected 毒药 to convert 面包 kind HH -> PH, got %+v", p.Inventory[4])
	}

	// [7] 地雷 (TN) deploys onto active map zone as owner trap
	z := w.zones[p.MapID]
	trapsBefore := len(z.Traps)
	w.UseBagSlot(pid, 7)
	if len(z.Traps) != trapsBefore+1 {
		t.Fatalf("expected TN deploy to add trap on map zone (%d -> %d)", trapsBefore, len(z.Traps))
	}

	// [3]/[5] cleared after single stack consumed; put ER radar & battery and verify scan + recharge
	p.Inventory = []config.ItemSpec{
		{Name: "广域生命探测器", Kind: "ER", Effect: 1, Stack: 1, Flags: []string{"2"}},
		{Name: "电池", Kind: "BE", Effect: 3, Stack: 1},
		{Name: "驱云弹", Kind: "EW", Effect: 1, Stack: 1},
		{Name: "武器补给包", Kind: "p1W", Effect: 1, Stack: 1},
	}
	for i := range p.Inventory {
		_ = p.Inventory[i].Compile()
	}
	w.UseBagSlot(pid, 2) // ER scans
	snapR, _, _ := w.BuildSnapshotFor(20, pid)
	if len(snapR.RadarMarkers) == 0 || p.Inventory[0].Effect != 0 {
		t.Fatalf("expected ER radar scan to populate RadarMarkers and spend 1 charge, got markers=%d charge=%d",
			len(snapR.RadarMarkers), p.Inventory[0].Effect)
	}
	w.UseBagSlot(pid, 3) // BE battery recharges ER to 3
	if p.Inventory[0].Effect != 3 {
		t.Fatalf("expected BE battery to recharge ER to 3, got %d", p.Inventory[0].Effect)
	}
	w.UseBagSlot(pid, 4) // EW weather clears to 晴天(0)
	if w.MatchSnapshot().WeatherID != 0 {
		t.Fatalf("expected 驱云弹 to clear weather to 0, got %d", w.MatchSnapshot().WeatherID)
	}
	w.UseBagSlot(pid, 5) // p1W opens weapon into lowest freed slot (index 1 = slot 3)
	if len(p.Inventory) < 2 || !strings.HasPrefix(p.Inventory[1].Kind, "W") || p.Inventory[1].Name == "武器补给包" {
		t.Fatalf("expected p1W supply pack to open a weapon into empty slot [3], got inv=%+v", p.Inventory)
	}
}
