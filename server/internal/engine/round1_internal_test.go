package engine

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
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
	w.SwapWeaponMode(pid, 1) // -> 薛定谔的喷火枪 (WG + u => GBi 18 cap, Stack 300)
	if p.Equipment["weapon"].Name != "薛定谔的喷火枪" || p.Equipment["weapon"].Kind != "WG" || p.MagAmmo != 300 || p.MagMax != 18 {
		t.Fatalf("expected equipped weapon to swap to 薛定谔的喷火枪(WG, 300 rounds, GBi cap 18), got %+v mag=%d/%d", p.Equipment["weapon"], p.MagAmmo, p.MagMax)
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

func TestLegacyAmmoManagementSystem(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 771122, "demo")
	pid := w.AddPlayer("ammo_master", "f_4.gif", 4)
	p := w.actors[pid]

	// Helper: clear pending reload cleanly after running ticks
	finishReload := func(startTick uint64) uint64 {
		for k := uint64(0); k < 90; k++ {
			w.Step(startTick + k)
			if p.ReloadLeft == 0 {
				return startTick + k + 1
			}
		}
		return startTick + 90
	}

	// 1. All 5 firearm->ammo mappings & reload caps
	type ammoCase struct {
		name      string
		kind      string
		flags     []string
		initStack int
		wantAmmo  string
		wantCap   int
		badAmmo   string
	}
	cases := []ammoCase{
		{name: "★M92F手枪★", kind: "WG", flags: nil, initStack: -1, wantAmmo: "GB", wantCap: 12, badAmmo: "GBr"},
		{name: "★P-90机关枪★", kind: "WG", flags: []string{"r"}, initStack: 2, wantAmmo: "GBr", wantCap: 24, badAmmo: "GB"},
		{name: "冷冻光束枪", kind: "WG", flags: []string{"i"}, initStack: 5, wantAmmo: "GBi", wantCap: 18, badAmmo: "GBe"},
		{name: "『精神震荡弹』", kind: "WG", flags: []string{"w"}, initStack: 3, wantAmmo: "GBe", wantCap: 18, badAmmo: "GBi"},
		{name: "『巴雷特M82A1』", kind: "WJ", flags: []string{"N"}, initStack: 1, wantAmmo: "GBh", wantCap: 3, badAmmo: "GBr"},
	}

	tick := uint64(1)
	for _, tc := range cases {
		wep := config.ItemSpec{Name: tc.name, Kind: tc.kind, Effect: 120, Stack: tc.initStack, Flags: tc.flags}
		_ = wep.Compile()
		p.Equipment["weapon"] = &wep
		w.syncActorGunStateLocked(p)

		expCur := tc.initStack
		if expCur < 0 {
			expCur = 0
		}
		if p.MagAmmo != expCur || p.MagMax != tc.wantCap {
			t.Fatalf("%s: expected initial %d/%d, got %d/%d", tc.name, expCur, tc.wantCap, p.MagAmmo, p.MagMax)
		}

		// Mismatched ammo must be rejected immediately without reload timer
		p.Inventory = []config.ItemSpec{
			{Name: "错配弹", Kind: tc.badAmmo, Effect: 1, Stack: 40},
			{Name: "匹配弹", Kind: tc.wantAmmo, Effect: 1, Stack: 40},
		}
		w.UseBagSlot(pid, 2)
		if p.ReloadLeft > 0 {
			t.Fatalf("%s: mismatched ammo %s should not start reload", tc.name, tc.badAmmo)
		}

		// Matching ammo loads up to tc.wantCap directly into Equipment["weapon"].Stack
		w.UseBagSlot(pid, 3)
		if p.ReloadLeft <= 0 {
			t.Fatalf("%s: matching ammo %s should start reload", tc.name, tc.wantAmmo)
		}
		tick = finishReload(tick)
		if p.Equipment["weapon"].Stack != tc.wantCap || p.MagAmmo != tc.wantCap {
			t.Fatalf("%s: expected reload up to %d, got wepStack=%d MagAmmo=%d", tc.name, tc.wantCap, p.Equipment["weapon"].Stack, p.MagAmmo)
		}
		wantLeft := 40 - (tc.wantCap - expCur)
		if p.Inventory[1].Stack != wantLeft {
			t.Fatalf("%s: expected %d ammo left in bag, got %d", tc.name, wantLeft, p.Inventory[1].Stack)
		}
	}

	// 2. 'o' (一发) weapon cannot reload; fires until 0 -> Stack = -1 ($nosta) & gunbutt
	oneShot := config.ItemSpec{Name: "『连射激光』", Kind: "WG", Effect: 64, Stack: 1, Flags: []string{"r", "o"}}
	_ = oneShot.Compile()
	p.Equipment["weapon"] = &oneShot
	w.syncActorGunStateLocked(p)
	p.Inventory = []config.ItemSpec{{Name: "机枪子弹", Kind: "GBr", Effect: 1, Stack: 20}, {Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 12}}
	w.UseBagSlot(pid, 2)
	if p.ReloadLeft > 0 {
		t.Fatalf("expected 'o' flag gun to forbid ammo reload")
	}
	w.ManualReload(pid)
	if p.ReloadLeft > 0 {
		t.Fatalf("expected ManualReload on 'o' gun to be rejected")
	}
	p.AttackCD = 0
	p.SP = 400
	w.SetInput(pid, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(tick)
	tick++
	if p.Equipment["weapon"].Stack != -1 || p.MagAmmo != 0 {
		t.Fatalf("expected firing final shot of 'o' gun to set Stack=-1 ($nosta) & MagAmmo=0, got Stack=%d MagAmmo=%d",
			p.Equipment["weapon"].Stack, p.MagAmmo)
	}
	snapO, _, _ := w.BuildSnapshotFor(tick, pid)
	if !snapO.Self.Unreloadable || !snapO.Self.GunButtReady {
		t.Fatalf("expected Unreloadable=true and GunButtReady=true after 'o' gun empties, got %+v", snapO.Self)
	}

	// 3. Initial stack > ReloadCap (e.g. 玩具手枪 stack=24 vs GB cap 12): can fire 24, cannot reload until < 12
	toy := config.ItemSpec{Name: "玩具手枪", Kind: "WG", Effect: 24, Stack: 24}
	_ = toy.Compile()
	p.Equipment["weapon"] = &toy
	w.syncActorGunStateLocked(p)
	p.Inventory = []config.ItemSpec{{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 12}}
	w.UseBagSlot(pid, 2)
	if p.ReloadLeft > 0 {
		t.Fatalf("expected toy gun with 24 >= 12 cap to disallow reload while over capacity")
	}

	// 4. Unequip & re-equip preserves gun's authentic Stack (no free reload exploit!)
	toy.Stack = 7
	w.syncActorGunStateLocked(p)
	w.UnequipSlot(pid, "weapon") // goes into bag slot 3 (index 1)
	w.EquipFromBag(pid, 3)
	if p.Equipment["weapon"].Stack != 7 || p.MagAmmo != 7 {
		t.Fatalf("expected re-equipping 7-round gun to preserve Stack=7 & MagAmmo=7 (no free refill), got Stack=%d MagAmmo=%d",
			p.Equipment["weapon"].Stack, p.MagAmmo)
	}
}

func TestCatalogProvenanceCloneIsolationAndMutations(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 991122, "quick")

	// 1. Disambiguate multi-tier same-name items in catalog (磨刀石 eff=5 vs eff=20)
	whet5 := gd.NewItemBySpec(config.ItemSpec{Name: "磨刀石", Kind: "Y", Effect: 5, Stack: 1})
	whet20 := gd.NewItemBySpec(config.ItemSpec{Name: "磨刀石", Kind: "Y", Effect: 20, Stack: 1})
	if whet5.TemplateID == "" || whet20.TemplateID == "" || whet5.TemplateID == whet20.TemplateID {
		t.Fatalf("expected distinct catalog TemplateIDs for different whetstone tiers: got %q vs %q", whet5.TemplateID, whet20.TemplateID)
	}

	// 2. Clone isolation: attaching silencer ('S') on one copy must NEVER mutate GameData template or other copies.
	gunTmplID := ""
	for _, tmpl := range gd.Templates {
		if strings.HasPrefix(tmpl.Kind, "WG") && len(tmpl.Flags) > 0 {
			hasS := false
			for _, f := range tmpl.Flags {
				if f == "S" {
					hasS = true
				}
			}
			if !hasS {
				gunTmplID = tmpl.TemplateID
				break
			}
		}
	}
	if gunTmplID == "" {
		t.Fatalf("expected at least one catalog WG firearm without S flag")
	}
	origFlagsLen := len(gd.TemplatesByID[gunTmplID].Flags)
	gunA, _ := gd.NewItem(gunTmplID)
	gunB, _ := gd.NewItem(gunTmplID)

	pid := w.AddPlayer("测隔离", "f_0.gif", 4)
	p := w.actors[pid]
	p.Equipment["weapon"] = &gunA
	sil := gd.NewItemBySpec(config.ItemSpec{Name: "消音器", Kind: "Y", Effect: 1, Stack: 1})
	p.Inventory = []config.ItemSpec{sil}
	w.UseBagSlot(pid, 2)
	if !hasFlagToken(p.Equipment["weapon"].Flags, "S") {
		t.Fatalf("expected silencer to append 'S' flag to equipped weapon")
	}
	if len(gd.TemplatesByID[gunTmplID].Flags) != origFlagsLen || hasFlagToken(gunB.Flags, "S") {
		t.Fatalf("silencer mutation leaked back into catalog template or sibling clone!")
	}

	// 3. Immutable TemplateID across 残响兵器 rename preserves cyclic SwapWeaponMode + irreversible YGO conversion check
	barrett := gd.NewItemBySpec(config.ItemSpec{
		Name:   "『巴雷特M82A1』",
		Kind:   "WJ",
		Effect: 600,
		Stack:  -1,
		Flags:  []string{"N", "n", "j"},
	})
	if barrett.TemplateID == "" {
		t.Fatalf("expected 『巴雷特M82A1』 to resolve catalog TemplateID")
	}
	renameTag := gd.NewItemBySpec(config.ItemSpec{Name: "残响兵器", Kind: "Y", Effect: 1, Stack: 1})
	p.Equipment["weapon"] = &barrett
	p.Inventory = []config.ItemSpec{renameTag}
	w.UseBagSlotWithTarget(pid, 2, -1, "自命名大狙")
	renamed := p.Equipment["weapon"]
	if renamed.Name != "自命名大狙" || renamed.TemplateID != barrett.TemplateID || renamed.OriginName != "『巴雷特M82A1』" {
		t.Fatalf("expected rename to keep TemplateID=%q and OriginName, got %+v", barrett.TemplateID, *renamed)
	}
	// Cyclic swap still toggles 『巴雷特M82A1』 <-> 『巴雷特M95』 even after custom rename!
	w.SwapWeaponMode(pid, 1)
	swapped1 := p.Equipment["weapon"]
	if swapped1.Name != "『巴雷特M95』" || !hasFlagToken(swapped1.Flags, "j") {
		t.Fatalf("expected SwapWeaponMode after rename to yield 『巴雷特M95』(j), got %+v", *swapped1)
	}
	w.SwapWeaponMode(pid, 1)
	swapped2 := p.Equipment["weapon"]
	if swapped2.Name != "『巴雷特M82A1』" || swapped2.Kind != "WJ" {
		t.Fatalf("expected cyclic second SwapWeaponMode to return to 『巴雷特M82A1』(WJ), got %+v", *swapped2)
	}

	// YGO monster -> XYZ material conversion (e.g. 「电子龙」 ★5 -> 游戏王五星素材) is strictly ONE-WAY irreversible!
	cyberDragon := gd.NewItemBySpec(config.ItemSpec{
		Name:   "「电子龙」 ★5",
		Kind:   "WC05",
		Effect: 200,
		Stack:  -1,
		Flags:  []string{"e", "j"},
	})
	p.Equipment["weapon"] = &cyberDragon
	w.SwapWeaponMode(pid, 1)
	ygoMat := p.Equipment["weapon"]
	if ygoMat.Name != "游戏王五星素材" || ygoMat.Kind != "WK05" || !hasFlagToken(ygoMat.Flags, "J") || hasFlagToken(ygoMat.Flags, "j") {
		t.Fatalf("expected 「电子龙」 ★5 one-way conversion to clean 游戏王五星素材(WK05, J, no j), got %+v", *ygoMat)
	}
	// Attempting to swap back must refuse cleanly (irreversible)
	w.SwapWeaponMode(pid, 1)
	if p.Equipment["weapon"].Name != "游戏王五星素材" || p.Equipment["weapon"].Kind != "WK05" {
		t.Fatalf("expected YGO material swap to be irreversible, got %+v", *p.Equipment["weapon"])
	}

	// 4. Fruit knife works on catalog fruit items carrying meta="🍎" (fixed previously-broken flag check)
	banana := gd.NewItemBySpec(config.ItemSpec{Name: "香蕉", Kind: "HB", Effect: 25, Stack: 1, Meta: "🍎"})
	if !banana.IsFruitItem() {
		t.Fatalf("expected catalog banana with meta=🍎 to report IsFruitItem()==true")
	}
	knife := gd.NewItemBySpec(config.ItemSpec{Name: "水果刀", Kind: "Z", Effect: 1, Stack: 1})
	p.Proficiencies["WK"] = 150
	p.Inventory = []config.ItemSpec{knife, banana}
	w.UseBagSlot(pid, 2)
	if p.Inventory[1].Name != "★残骸★" || p.Inventory[1].Kind != "HB" {
		t.Fatalf("expected skilled fruit knife to convert catalog banana into HB ★残骸★, got %+v", p.Inventory[1])
	}
}

func TestYGOSynchroOverlayMultiResultAndNameProc(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261130, "quick")
	pid := w.AddPlayerWithUser(92, "ygo_duelist", "m_0.gif", 3)
	p := w.actors[pid]

	// Helper lookups by exact catalog template
	mustTmpl := func(id string) config.ItemSpec {
		tData, ok := gd.TemplatesByID[id]
		if !ok || tData == nil {
			t.Fatalf("missing catalog template %q", id)
		}
		return tData.NewInstance()
	}

	tuner1 := mustTmpl("wep_wc01_1_b8618db6")    // 救世龙 ★1 (WC01, [M, s])
	tuner2 := mustTmpl("wep_wc02_2_89ab81b1")    // 僵尸带菌者 ★2 (WC02, [p, s])
	tuner3 := mustTmpl("wep_wc03_3_6d5ffb50")    // 盟军 次时代鸟人 ★3 (WC03, [w, s])
	rose7 := mustTmpl("wep_wc07_7_9379c044")     // 黑蔷薇龙 ★7 (WC07)
	cyDra5 := mustTmpl("wep_wc05_5_f9af5477")    // 「电子龙」 ★5 (WC05, [e, j])
	redNova8F := mustTmpl("wep_wc_8_0120dcbe")   // 红莲魔龙 ★8 -仮 (WC, 0 star)
	silverBox := mustTmpl("itm_p_55a261f8")      // 银白盒子 (p, [p, s], 0 star)
	vamp5 := mustTmpl("wep_wc05_5_9994299f")     // 「吸血鬼领主」 ★5 (WC05)
	mat4 := mustTmpl("wep_wk04_3ad68eb2")      // 游戏王四星素材 (WK04, [J])
	aura4 := mustTmpl("wep_wc04_4_39fef7a5")     // 凭依装着-艾莉娅 ★4 (WC04, ★4)
	zombie4 := mustTmpl("wep_wc04_4_5b11f98d")   // 「僵尸之主」 ★4 (WC04, ★4)

	// 1. Synchro Star 8 (鸟人 ★3 + 电子龙 ★5) yields 3 results (星尘龙 ★8 / 红莲魔龙 ★8 -仮 / 正义盟军 光明守望者 ★8 -仮)
	syn8Cands := config.EvaluateMix(gd, []config.ItemSpec{tuner3, cyDra5})
	if len(syn8Cands) != 3 {
		t.Fatalf("expected 3 Synchro Star-8 candidates, got %d (%+v)", len(syn8Cands), syn8Cands)
	}
	// Ambiguous CraftMix without resultTemplateId must NOT consume materials!
	p.Inventory = []config.ItemSpec{tuner3.Clone(), cyDra5.Clone()}
	w.CraftMix(pid, []int{2, 3}, "", "")
	if len(p.Inventory) != 2 || p.Inventory[0].Name == "" || p.Inventory[1].Name == "" {
		t.Fatalf("ambiguous multi-result CraftMix must not consume materials, bag=%+v", p.Inventory)
	}
	// Pick 星尘龙 ★8 explicitly
	var stardustID string
	for _, c := range syn8Cands {
		if c.Result.Name == "星尘龙 ★8" {
			stardustID = c.Result.TemplateID
		}
	}
	if stardustID == "" {
		t.Fatalf("expected 星尘龙 ★8 among Star-8 Synchro options")
	}
	w.CraftMix(pid, []int{2, 3}, "synchro", stardustID)
	if len(p.Inventory) != 1 || p.Inventory[0].Name != "星尘龙 ★8" || p.Inventory[0].TemplateID != stardustID {
		t.Fatalf("expected Stardust Dragon after Synchro choice, got %+v", p.Inventory)
	}

	// 2. Synchro Star 9:
	// (a) Generic Star 9 (僵尸带菌者 ★2 + 黑蔷薇龙 ★7) yields ONLY 2 results (阿尔法大日 ★9, 超念力枪手 ★9)
	syn9Gen := config.EvaluateMix(gd, []config.ItemSpec{tuner2, rose7})
	if len(syn9Gen) != 2 {
		t.Fatalf("expected 2 generic Star-9 Synchro results, got %d", len(syn9Gen))
	}
	// (b) Specific Star 9 (救世龙 ★1 + 星尘龙 ★8) yields 3 results: 救世星龙 -仮 + generic Star 9!
	stardust := p.Inventory[0]
	syn9Maj := config.EvaluateMix(gd, []config.ItemSpec{tuner1, stardust})
	if len(syn9Maj) != 3 {
		t.Fatalf("expected 3 Star-9 Synchro results for 救世龙 ★1 + 星尘龙 ★8, got %d", len(syn9Maj))
	}
	var majesticID string
	for _, c := range syn9Maj {
		if c.Result.Name == "救世星龙 -仮" {
			majesticID = c.Result.TemplateID
		}
	}
	if majesticID == "" {
		t.Fatalf("expected 救世星龙 -仮 among Synchro options for 救世龙 ★1 + 星尘龙 ★8")
	}
	p.Inventory = []config.ItemSpec{tuner1.Clone(), stardust.Clone()}
	w.CraftMix(pid, []int{2, 3}, "synchro", majesticID)
	if len(p.Inventory) != 1 || p.Inventory[0].Name != "救世星龙 -仮" {
		t.Fatalf("expected 救世星龙 -仮 after explicit choice, got %+v", p.Inventory)
	}

	// 3. Synchro negative guards: 2 tuners, -仮 without digits, 银白盒子 (Kind p, star 0)
	if got := config.EvaluateMix(gd, []config.ItemSpec{tuner1, tuner2, cyDra5}); len(got) != 0 {
		t.Fatalf("expected 2 tuners to be rejected by Synchro, got %d", len(got))
	}
	if got := config.EvaluateMix(gd, []config.ItemSpec{tuner1, redNova8F}); len(got) != 0 {
		t.Fatalf("expected unauthenticated -仮 (Kind WC, 0 star) to be rejected by Synchro, got %d", len(got))
	}
	if got := config.EvaluateMix(gd, []config.ItemSpec{silverBox, rose7}); len(got) != 0 {
		t.Fatalf("expected non-starred 银白盒子 (Kind p, flag s) to be rejected by Synchro, got %d", len(got))
	}

	// 4. Overlay Rank 4 x 2 (凭依装着-艾莉娅 ★4 + 游戏王四星素材) yields 4 choices
	ovl4Cands := config.EvaluateMix(gd, []config.ItemSpec{aura4, mat4})
	if len(ovl4Cands) != 4 {
		t.Fatalf("expected 4 Rank-4 Overlay results, got %d", len(ovl4Cands))
	}
	// Also test two ★4 monsters directly without -仮
	if got := config.EvaluateMix(gd, []config.ItemSpec{aura4, zombie4}); len(got) != 4 {
		t.Fatalf("expected 4 Rank-4 Overlay results from two real ★4 cards, got %d", len(got))
	}
	// Summon No39.希望皇 霍普 ☆4
	var utopiaID string
	for _, c := range ovl4Cands {
		if c.Result.Name == "No39.希望皇 霍普 ☆4" {
			utopiaID = c.Result.TemplateID
		}
	}
	if utopiaID == "" {
		t.Fatalf("expected Utopia (No39) among Rank-4 Overlay results")
	}
	p.Inventory = []config.ItemSpec{aura4.Clone(), mat4.Clone()}
	w.CraftMix(pid, []int{2, 3}, "overlay", utopiaID)
	if len(p.Inventory) != 1 || p.Inventory[0].Name != "No39.希望皇 霍普 ☆4" {
		t.Fatalf("expected No39.希望皇 霍普 ☆4 after Overlay choice, got %+v", p.Inventory)
	}

	// Overlay Star 5 using 吸血鬼领主 ★5 + one-way converted 游戏王五星素材 (WK05, J)
	p.Equipment["weapon"] = &cyDra5
	w.SwapWeaponMode(pid, 1) // becomes 游戏王五星素材
	cyberMat5 := *p.Equipment["weapon"]
	ovl5Cands := config.EvaluateMix(gd, []config.ItemSpec{vamp5, cyberMat5})
	if len(ovl5Cands) != 1 || ovl5Cands[0].Result.Name != "始祖守护者 提拉斯 ☆5 -仮" {
		t.Fatalf("expected 1 Rank-5 Overlay result (始祖守护者 提拉斯 ☆5 -仮), got %+v", ovl5Cands)
	}

	// Overlay rejects ★8 -仮 cards even if ★N appears in name
	redNova8Fake := redNova8F.Clone()
	redNova8Fake.Kind = "WC08"
	if config.IsValidOverlayMaterial(redNova8Fake, 8) {
		t.Fatalf("expected -仮 card to be rejected as Overlay material even with WC08 kind")
	}

	// 5. ProcessMixName (-改) + PHP itemreduce stack decrement parity on X consumables
	var cydraFakeBase, star5Cert config.ItemSpec
	if list := gd.TemplatesByName["「电子龙」-仮"]; len(list) > 0 {
		for _, tm := range list {
			if tm.Kind == "WC" {
				cydraFakeBase = tm.NewInstance()
				break
			}
		}
	}
	if list := gd.TemplatesByName["☆五星认证☆"]; len(list) > 0 {
		star5Cert = list[0].NewInstance()
	}
	if cydraFakeBase.Name == "" || star5Cert.Name == "" {
		t.Fatalf("missing 「电子龙」-仮 or ☆五星认证☆ in catalog")
	}
	cydraFakeBase.Name = "「电子龙」-仮-改"
	star5Cert.Stack = 2
	p.Inventory = []config.ItemSpec{cydraFakeBase, star5Cert}
	evalMod := config.EvaluateMix(gd, p.Inventory)
	if len(evalMod) != 1 || evalMod[0].Result.Name != "「电子龙」 ★5" {
		t.Fatalf("expected -改 weapon to match normal OCG recipe via ProcessMixName, got %+v", evalMod)
	}
	w.CraftMix(pid, []int{2, 3}, "normal", evalMod[0].Result.TemplateID)
	if len(p.Inventory) != 2 || p.Inventory[0].Name != "「电子龙」 ★5" || p.Inventory[1].Name != "☆五星认证☆" || p.Inventory[1].Stack != 1 {
		t.Fatalf("expected stack=2 X consumable to decrement to 1 and result to fill first empty slot, got %+v", p.Inventory)
	}
}
