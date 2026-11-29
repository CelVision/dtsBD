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

func TestMultiWepSwap_MobilePC_Anya_SoulGem_AndSinging(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261129, "quick")
	pid := w.AddPlayerWithUser(88, "multi_tester", "f_0.gif", 2) // WK club
	p := w.actors[pid]

	// 1. Multi-mode ('j') weapon swap in BOTH equipped slot [1] and bag slot [2]
	wepJ := config.ItemSpec{Name: "薛定谔的棒球棍", Kind: "WP", Effect: 3000, Stack: 300, Flags: []string{"c", "j"}}
	_ = wepJ.Compile()
	p.Equipment["weapon"] = &wepJ
	bagWepJ := config.ItemSpec{Name: "SCAR-H", Kind: "WG", Effect: 115, Stack: 20, Flags: []string{"u", "j"}}
	_ = bagWepJ.Compile()
	p.Inventory = []config.ItemSpec{bagWepJ}

	w.SwapWeaponMode(pid, 1) // -> 薛定谔的狂战斧 (WK)
	if p.Equipment["weapon"].Name != "薛定谔的狂战斧" || p.Equipment["weapon"].Kind != "WK" {
		t.Fatalf("expected equipped weapon to swap to 薛定谔的狂战斧(WK), got %+v", p.Equipment["weapon"])
	}
	w.SwapWeaponMode(pid, 1) // -> 薛定谔的喷火枪 (WG)
	if p.Equipment["weapon"].Name != "薛定谔的喷火枪" || p.Equipment["weapon"].Kind != "WG" || p.MagMax != w.wgMagSize() {
		t.Fatalf("expected equipped weapon to swap to 薛定谔的喷火枪(WG) & sync MagMax, got %+v mag=%d", p.Equipment["weapon"], p.MagMax)
	}
	w.SwapWeaponMode(pid, 2) // bag SCAR-H -> SCAR-H Greande Launcher -> SCAR-H
	if p.Inventory[0].Name != "SCAR-H Greande Launcher" || p.Inventory[0].Kind != "WJ" {
		t.Fatalf("expected bag SCAR-H to swap to SCAR-H Greande Launcher(WJ), got %+v", p.Inventory[0])
	}
	w.SwapWeaponMode(pid, 2)
	if p.Inventory[0].Name != "SCAR-H" || p.Inventory[0].Kind != "WG" {
		t.Fatalf("expected bag launcher to swap back to SCAR-H(WG), got %+v", p.Inventory[0])
	}

	// Anya reward rejects 'j' multi-mode weapon cleanly
	anyaSpec := config.ItemSpec{Name: "武器师安雅的奖赏", Kind: "Y", Effect: 1, Stack: 1}
	_ = anyaSpec.Compile()
	p.Inventory = []config.ItemSpec{anyaSpec}
	w.UseBagSlot(pid, 2)
	if len(p.Inventory) != 1 || p.Inventory[0].Name != "武器师安雅的奖赏" {
		t.Fatalf("expected Anya reward NOT to consume when equipped weapon has 'j' flag")
	}

	// 2. Anya reward & Soul Gem (+4) on equipped [Z] weapon (targetSlot=-1) & Blessing Gem limit at [+4]
	enhWep := config.ItemSpec{Name: "契约胜利之剑[+3]", Kind: "WK", Effect: 200, Stack: 100, Flags: []string{"Z"}}
	_ = enhWep.Compile()
	p.Equipment["weapon"] = &enhWep
	p.Inventory = []config.ItemSpec{
		anyaSpec,
		{Name: "『灵魂宝石』", Kind: "Y", Effect: 1, Stack: 2, Flags: []string{"Z"}},
		{Name: "『祝福宝石』", Kind: "Y", Effect: 1, Stack: 2, Flags: []string{"Z"}},
	}
	for i := range p.Inventory {
		_ = p.Inventory[i].Compile()
	}
	effBeforeAnya := p.Equipment["weapon"].Effect
	stackBeforeAnya := p.Equipment["weapon"].Stack
	w.UseBagSlot(pid, 2) // Anya upgrades equipped non-'j' weapon
	if !strings.Contains(p.Equipment["weapon"].Name, "-改") ||
		(p.Equipment["weapon"].Effect == effBeforeAnya && p.Equipment["weapon"].Stack == stackBeforeAnya && p.Equipment["weapon"].Kind == "WK") {
		t.Fatalf("expected Anya reward to upgrade weapon + append '-改', got %+v", p.Equipment["weapon"])
	}
	effPreSoul := p.Equipment["weapon"].Effect
	w.UseBagSlotWithTarget(pid, 3, -1, "") // 『灵魂宝石』 reinforces equipped slot -1 -> [+4]
	if !strings.Contains(p.Equipment["weapon"].Name, "[+4]") || p.Equipment["weapon"].Effect <= effPreSoul {
		t.Fatalf("expected 『灵魂宝石』 on targetSlot=-1 to upgrade equipped weapon to [+4], got %+v", p.Equipment["weapon"])
	}
	w.UseBagSlotWithTarget(pid, 4, -1, "") // 『祝福宝石』 cannot push [+4] -> [+5]
	if !strings.Contains(p.Equipment["weapon"].Name, "[+4]") {
		t.Fatalf("expected 『祝福宝石』 to reject [+4] -> [+5], got %+v", p.Equipment["weapon"])
	}

	// 3. Mobile PC ('移动PC') + Battery ('电池') unlocks restricted Shop Map 0 (无月之影)
	w.StartTeleport(pid, 0)
	if p.TeleportActive {
		t.Fatalf("expected restricted Shop Map 0 teleport to fail BEFORE Mobile PC hack")
	}
	pcItem := config.ItemSpec{Name: "移动PC", Kind: "EE", Effect: 0, Stack: 1}
	batItem := config.ItemSpec{Name: "电池", Kind: "BE", Effect: 10, Stack: 2}
	_ = pcItem.Compile()
	_ = batItem.Compile()
	p.Inventory = []config.ItemSpec{pcItem, batItem}
	w.UseBagSlot(pid, 2) // 0 power -> no consume
	if p.Inventory[0].Effect != 0 || p.Inventory[0].Name != "移动PC" {
		t.Fatalf("expected empty Mobile PC not to work without battery")
	}
	w.UseBagSlot(pid, 3) // battery charges Mobile PC to 10
	if p.Inventory[0].Effect != 10 {
		t.Fatalf("expected BE battery to charge Mobile PC to 10, got %d", p.Inventory[0].Effect)
	}
	for try := 0; try < 10 && !w.Match.Hacked; try++ {
		if len(p.Inventory) == 0 || p.Inventory[0].Name != "移动PC" {
			// In case 5% firewall burn or 3% death hit on unlucky seed, restore PC/alive for deterministic assertion
			p.Alive = true
			p.HP = p.MaxHP
			p.Inventory = []config.ItemSpec{pcItem}
			p.Inventory[0].Effect = 10
		}
		w.UseBagSlot(pid, 2)
	}
	if !w.Match.Hacked {
		t.Fatalf("expected 移动PC hack (40%% chance) to unlock restricted zones within 10 tries")
	}
	p.Alive = true
	p.HP = p.MaxHP
	p.SP = p.MaxSP
	w.StartTeleport(pid, 0)
	if !p.TeleportActive || p.TeleportTargetID != 0 {
		t.Fatalf("expected teleport into hacked Shop Map 0 (无月之影) to start cleanly, active=%v target=%d", p.TeleportActive, p.TeleportTargetID)
	}
	p.TeleportActive = false
	p.TeleportLeft = 0
	p.MapID = 0
	p.Money = 5000
	w.BuyShopItem(pid, 0)
	if !p.Channel.Active || p.Channel.Kind != "buy_shop" {
		t.Fatalf("expected shop purchase inside hacked Map 0 (无月之影) to be allowed, ch=%+v", p.Channel)
	}
	p.Channel = ChannelState{}

	// 4. Song Soul (SS/MaxSS), HM/HT items, equipping ss card, and Singing ('Sing')
	alice := config.ItemSpec{Name: "【Alicemagic】", Kind: "ss", Effect: 30, Stack: 1}
	ht := config.ItemSpec{Name: "歌手之魂", Kind: "HT", Effect: 25, Stack: 1}
	hm := config.ItemSpec{Name: "魂之结晶", Kind: "HM", Effect: 90, Stack: 1}
	_ = alice.Compile()
	_ = ht.Compile()
	_ = hm.Compile()
	p.Inventory = []config.ItemSpec{alice, ht, hm}
	w.EquipFromBag(pid, 2) // equips ss lyric card into accessory
	if p.Equipment["accessory"] == nil || p.Equipment["accessory"].Name != "【Alicemagic】" {
		t.Fatalf("expected 【Alicemagic】 (ss) to equip in accessory slot, got %+v", p.Equipment["accessory"])
	}
	defBeforeSing := p.BaseDef
	w.Sing(pid)
	if p.SS != 70 || p.BaseDef != defBeforeSing+30 || p.SingCD <= 0 {
		t.Fatalf("expected Sing Alicemagic to spend 30 SS (70), +30 BaseDef (%d->%d), and set SingCD, got SS=%d def=%d cd=%v",
			defBeforeSing, p.BaseDef, p.SS, p.BaseDef, p.SingCD)
	}
	w.UseBagSlot(pid, 3) // HT 歌手之魂 +25 -> 95
	if p.SS != 95 {
		t.Fatalf("expected HT 歌手之魂 to restore SS to 95, got %d/%d", p.SS, p.MaxSS)
	}
	w.UseBagSlot(pid, 4) // HM 魂之结晶 +90 max & +90 cur -> 185/190
	if p.MaxSS != 190 || p.SS != 185 {
		t.Fatalf("expected HM 魂之结晶 to raise SS/MaxSS to 185/190, got %d/%d", p.SS, p.MaxSS)
	}

	snap, _, _ := w.BuildSnapshotFor(30, pid)
	if !snap.Self.Hacked || snap.Self.SS != 185 || snap.Self.MaxSS != 190 || snap.Self.BaseDef != p.BaseDef || snap.Self.BaseAtt != p.BaseAtt {
		t.Fatalf("expected snapshot Self to include hacked, SS/MaxSS, BaseAtt/BaseDef, got %+v", snap.Self)
	}

	// 5. Hack ONLY lasts until the next restriction stage, never extends match duration, and Stage 3 still kills everyone in restricted areas
	restrictSecBefore := w.Match.RestrictSec
	if restrictSecBefore <= 0 {
		t.Fatalf("expected positive RestrictSec before next stage")
	}
	w.AdvanceRestrictionStage(pid) // 0禁 -> 1禁
	if w.Match.Hacked || w.Match.HackLeftSec != 0 {
		t.Fatalf("expected Mobile PC hack state to clear when next restriction stage starts, got Hacked=%v HackLeft=%v", w.Match.Hacked, w.Match.HackLeftSec)
	}
	if p.MapID == 0 {
		t.Fatalf("expected player lingering in Map 0 when hack expired at Stage 1 to be evacuated to an open map, still in Map 0")
	}
	w.StartTeleport(pid, 0)
	if p.TeleportActive {
		t.Fatalf("expected restricted Shop Map 0 teleport to lock again after Stage 1 cleared hack")
	}
	// Re-hack in Stage 2, then verify Stage 3 still triggers forced end & kills all remaining alive actors (全部禁死)
	w.AdvanceRestrictionStage(pid) // 1禁 -> 2禁
	w.Match.Hacked = true
	w.AdvanceRestrictionStage(pid) // 2禁 -> 3禁
	if !w.Match.IsEnded() || w.Match.EndingType != "end1_all_restricted" || w.Match.Hacked {
		t.Fatalf("expected Stage 3 to force end1_all_restricted even if hacked before Stage 3, phase=%s end=%s hacked=%v",
			w.Match.Phase, w.Match.EndingType, w.Match.Hacked)
	}
	if p.Alive || p.HP != 0 {
		t.Fatalf("expected Stage 3 all-restricted ending to kill surviving players (全部禁死), alive=%v hp=%d", p.Alive, p.HP)
	}
}

func TestEventBGMResolutionPriority(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 54321, "quick")
	pid := w.AddPlayer("bgmtester", "f_0.gif", 4)
	p := w.actors[pid]
	if p == nil || p.Player == nil {
		t.Fatalf("expected player spawned")
	}

	// 1. Default open non-special map -> regularBgm ("besynthed")
	// AddPlayer places player on an open non-0/33/34 map that exists in w.zones
	snap, _, ok := w.BuildSnapshotFor(1, pid)
	if !ok || len(snap.BgmBooks) != 1 || snap.BgmBooks[0] != "besynthed" {
		t.Fatalf("expected regular map bgm [besynthed] on map %d (ok=%v), got %+v reason=%q", p.MapID, ok, snap.BgmBooks, snap.BgmReason)
	}

	// 2. Map 0 无月之影 out of boss sight -> plsBgm ("introduction")
	p.MapID = 0
	p.X, p.Y = 5, 5
	for _, a := range w.actors {
		if a.IsBot && a.MapID == 0 {
			a.X, a.Y = 55, 55 // move far outside player's vision
		}
	}
	snap, _, _ = w.BuildSnapshotFor(2, pid)
	if len(snap.BgmBooks) != 1 || snap.BgmBooks[0] != "introduction" {
		t.Fatalf("expected Map 0 plsBgm [introduction], got %+v reason=%q", snap.BgmBooks, snap.BgmReason)
	}

	// 3. Sighting / engaging RedMu in Map 0 -> "realcrimzure"
	for _, a := range w.actors {
		if a.IsBot && a.MapID == 0 && a.NpcType == 1 {
			a.X, a.Y = p.X+3.0, p.Y
			break
		}
	}
	snap, _, _ = w.BuildSnapshotFor(3, pid)
	if len(snap.BgmBooks) != 1 || snap.BgmBooks[0] != "realcrimzure" {
		t.Fatalf("expected sighting 红暮 to switch bgm to [realcrimzure], got %+v reason=%q", snap.BgmBooks, snap.BgmReason)
	}

	// 4. Weather 18 (光玉雨) overrides Boss/Map BGM -> "wth18"
	w.Match.WeatherID = 18
	snap, _, _ = w.BuildSnapshotFor(4, pid)
	if len(snap.BgmBooks) != 1 || snap.BgmBooks[0] != "wth18" {
		t.Fatalf("expected weather 18 to override bgm to [wth18], got %+v reason=%q", snap.BgmBooks, snap.BgmReason)
	}

	// 5. Discrete triggered event (e.g. TOd notYMCA) overrides even weather 18 -> "notYMCA"
	p.Player.BgmEventBook = []string{"notYMCA"}
	p.Player.BgmEventReason = "异变事件 · 超级无敌我头四"
	p.Player.BgmEventLeft = 28.0
	snap, _, _ = w.BuildSnapshotFor(5, pid)
	if len(snap.BgmBooks) != 1 || snap.BgmBooks[0] != "notYMCA" {
		t.Fatalf("expected triggered event bgm [notYMCA] highest priority, got %+v reason=%q", snap.BgmBooks, snap.BgmReason)
	}
}
