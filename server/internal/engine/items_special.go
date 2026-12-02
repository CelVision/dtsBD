package engine

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

var enhanceLevelRe = regexp.MustCompile(`\[\+([0-9]+)\]`)

var hintNoteTexts = map[string]string{
	"提示纸条A": "“执■官其实都是幻影，那个红■的身上应该有召唤幻影的玩意。用那个东西然后打■幻影的话能用■戏解除■匙出去吧。”",
	"提示纸条B": "“是你...是■...■■...” 纸条已经损坏到完全没法读了。",
	"提示纸条C": "“如果能■前找到那个■洞...也■就能打开意■不到■门……”",
	"提示纸条D": "“Digital. 合成幻■控制密■，你需要三个■■....”",
	"提示纸条E": "“有一套和元素有关的符卡的公式是没有出现在帮助里面的，金木水火土在这里都能找到哦～”",
	"提示纸条F": "“喂你真的是全部买下来了么……这样的提示纸条不止这六种，其他的纸条估计被那两位撒出去了吧。总之祝你好运。”",
	"提示纸条G": "“上天保佑，请不要再让我在模拟战中被击坠了！——空羽 上。”",
	"提示纸条H": "“在研究施设里面出了大事的SCP竟然又输出了新的样本！按照董事长的意见就把这些家伙当作人体试验吧！”",
	"提示纸条I": "“制作神卡所用的各种认证都可以在商店里面买到。其实卡片真的有那么强大的力量么？”",
	"提示纸条J": "“果酱面包果然还是甜的好，哪怕是甜的生姜也能配制出如地雷般爆炸似的美味。祝你好运。”",
	"提示纸条K": "“■人吗？如果你看■这个纸条，请把它■到世界的尽■！”",
	"提示纸条L": "“木符？你当然需要树叶，然后说到树叶那是什么颜色？找一个颜色类似的东西合成就有了吧。”",
	"提示纸条M": "“火符？你当然需要找把火，然后说到火那是什么颜色？找一个颜色类似的东西合成就有了吧。”",
	"提示纸条N": "“土符？说到土那就是石头吧，然后说到石头那是什么颜色？找一个颜色类似的东西合成就有了吧。”",
	"提示纸条P": "“金符？这个的确很绕人……说到金那就是炼金，21世纪了，炼制一个金色方块需要什么？祝你好运。”",
	"提示纸条Q": "“据说在另外的空间里面，一个吸血鬼因为无聊就在她所居住的地方洒满了大雾，真任性。”",
	"提示纸条R": "“知道么，东方幻想乡 EXTRA 的最终攻击被老外们称作『幻月的Rape Time』，当然对象是你。”",
	"提示纸条S": "“Surface. 想要■解管■后台，你需要输入更高级的■■”",
	"提示纸条T": "“Tactic. #$%@.....?” 这段提示似乎损坏了。",
	"提示纸条U": "“纸条啥的……希望你不会在纸条上写自己的遗书。那会很无聊的。”",
}

func consumeOneItemStack(w *SimWorld, a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if it == nil || it.Stack < 0 {
		return
	}
	it.Stack--
	if it.Stack <= 0 {
		w.clearBagSlotLocked(a, hotbarSlot)
	}
}

func (w *SimWorld) giveItemOrDropLocked(a *Actor, item config.ItemSpec, sourceDesc string) {
	_ = item.Compile()
	if destKind, slot, merged, totalStk := w.acquireItemLocked(a, item); slot > 0 {
		if destKind == "weapon" || merged {
			w.pushLog(a.ID, "loot", formatAcquireLog(sourceDesc+"获得", item.Name, destKind, slot, merged, totalStk))
		} else {
			w.pushLog(a.ID, "loot", fmt.Sprintf("%s获得「%s」(%s 效%d/耐%d)，放入 %d 号位。",
				sourceDesc, item.Name, item.Kind, item.Effect, item.Stack, slot))
		}
		return
	}
	if z := w.zones[a.MapID]; z != nil {
		gid := w.allocID()
		w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: item, X: a.X, Y: a.Y, Tier: "ground"})
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("%s获得「%s」，因包裹已满掉落在脚下。", sourceDesc, item.Name))
}

func (w *SimWorld) drawFromPoolLocked(items []config.ItemSpec) (config.ItemSpec, bool) {
	if len(items) == 0 {
		return config.ItemSpec{}, false
	}
	for try := 0; try < 12; try++ {
		cand := items[w.rng.Intn(len(items))]
		if cand.Name != "" && cand.Kind != "" {
			cp := cand.Clone()
			_ = cp.Compile()
			return cp, true
		}
	}
	cp := items[0].Clone()
	_ = cp.Compile()
	return cp, cp.Name != ""
}

// UseBagSlotWithTarget executes either a direct consumable/utility/pack/trap/enhancement item
// or a targeted item operation (e.g., poisoning slot X, blessing slot X, renaming slot X).
func (w *SimWorld) UseBagSlotWithTarget(id uint64, hotbarSlot int, targetSlot int, textArg string) {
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
	_ = itemPtr.Compile()
	it := itemPtr.Clone()
	idx := hotbarSlot - 2

	if it.BehaviorID == config.BehaviorAmmo || isAmmoKind(it.Kind) {
		wepKey := w.equippedWeaponKey(a)
		if wepKey != "WG" && wepKey != "WJ" {
			w.pushLog(id, "loot", fmt.Sprintf("「%s」为弹药，需装备射系或重型射系武器方可使用装填。", it.Name))
			return
		}
		w.startReloadLocked(a, idx)
		return
	}

	if it.BehaviorID == config.BehaviorEquip || IsEquipmentKind(it.Kind) {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」为武器/防具，请在背包栏点击「装备」或按 M 菜单穿戴。", it.Name))
		return
	}

	// Channeled supplies / medical / stat / skill books
	if sec, moveCancels, dmgCancels, isChan := w.channelRuleForItem(it); isChan {
		a.Channel = ChannelState{
			Active:        true,
			Kind:          "consume",
			Label:         fmt.Sprintf("使用「%s」", it.Name),
			TotalSec:      sec,
			LeftSec:       sec,
			MoveCancels:   moveCancels,
			DamageCancels: dmgCancels,
			Slot:          hotbarSlot,
		}
		return
	}

	switch it.BehaviorID {
	case config.BehaviorDeferredStory:
		w.pushLog(id, "system", fmt.Sprintf("「%s」属于剧情/结局/后续 DLC 道具，当前版本暂未开放使用。", it.Name))

	case config.BehaviorNone:
		w.pushLog(id, "loot", fmt.Sprintf("「%s」(%s) 暂无直接使用效果，可用于合成配方。", it.Name, it.Kind))

	case config.BehaviorUtilHintNote:
		txt, ok := hintNoteTexts[it.Name]
		if !ok {
			txt = "纸条字迹已经模糊，似乎蕴含着常磐市的秘密。"
		}
		w.pushLog(id, "system", fmt.Sprintf("【%s】%s", it.Name, txt))

	case config.BehaviorPackInitWep, config.BehaviorPackInitEquip, config.BehaviorPackInitItem,
		config.BehaviorPackBox, config.BehaviorPackPresent, config.BehaviorPackVol1,
		config.BehaviorPackYGO, config.BehaviorPackFY:
		w.openGiftPackLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorModWhetstone, config.BehaviorModWhetDark, config.BehaviorModWhetSilence:
		w.useWhetstoneLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorModNail:
		w.useNailLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorModNeedle:
		w.useArmorPatchLocked(a, hotbarSlot, itemPtr, "body", "身体防具", "打了补丁")

	case config.BehaviorModButton:
		w.useArmorPatchLocked(a, hotbarSlot, itemPtr, "head", "头部防具", "钉上纽扣")

	case config.BehaviorModSilencer:
		w.useSilencerLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorModGemBless, config.BehaviorModGemSoul:
		w.useGemEnhanceLocked(a, hotbarSlot, itemPtr, targetSlot)

	case config.BehaviorModAnya:
		w.useAnyaRewardLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorModSimian:
		w.useSimianRewardLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilAnyaIce:
		w.pushLog(id, "loot", fmt.Sprintf("【%s】可用「火把」或「解冻药水」合成「武器师安雅的奖赏」，或与「传说的绒边手套」合成「女王蔷薇」。", it.Name))

	case config.BehaviorModRenameEquip:
		w.useRenameEquipLocked(a, hotbarSlot, itemPtr, targetSlot, textArg)

	case config.BehaviorUtilPoison:
		w.usePoisonLocked(a, hotbarSlot, itemPtr, targetSlot)

	case config.BehaviorUtilRadar:
		w.useRadarLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilMobilePC:
		w.useMobilePCLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilBattery:
		w.useBatteryLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilWeather:
		w.useWeatherControllerLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilMinesweeper:
		useMinesweeper := itemPtr
		w.useMinesweeperLocked(a, hotbarSlot, useMinesweeper)

	case config.BehaviorUtilDivine:
		w.useDivineLotLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilCorpseSweep:
		w.useCorpseSweepLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilTrapDeploy:
		w.useDeployTrapLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilSongMax:
		w.useSongMaxLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilSongHeal:
		w.useSongHealLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilSkillBookVS:
		w.useSkillBookVSLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilMirror:
		w.useMirrorLocked(a, itemPtr)

	case config.BehaviorUtilWater:
		w.useWaterLocked(a, hotbarSlot, itemPtr)

	case config.BehaviorUtilKnife:
		w.useFruitKnifeLocked(a, hotbarSlot, itemPtr)
	}
}

func (w *SimWorld) openGiftPackLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	origName := it.Name
	origKind := it.Kind
	origBeh := it.BehaviorID

	var picked config.ItemSpec
	var ok bool

	switch origBeh {
	case config.BehaviorPackInitWep:
		tiers := w.gd.LootPools.TieredPools["randomequip"].Tiers
		tierKey := "weaplow"
		if w.rng.Intn(100) >= 70 {
			tierKey = "weaphigh"
		}
		picked, ok = w.drawFromPoolLocked(tiers[tierKey])
	case config.BehaviorPackInitEquip:
		tiers := w.gd.LootPools.TieredPools["randomequip"].Tiers
		tierKey := "equiplow"
		if w.rng.Intn(100) >= 70 {
			tierKey = "equiphigh"
		}
		picked, ok = w.drawFromPoolLocked(tiers[tierKey])
	case config.BehaviorPackInitItem:
		tiers := w.gd.LootPools.TieredPools["randomequip"].Tiers
		tierKey := "itemlow"
		if w.rng.Intn(100) >= 70 {
			tierKey = "itemhigh"
		}
		picked, ok = w.drawFromPoolLocked(tiers[tierKey])
	case config.BehaviorPackBox, config.BehaviorPackYGO:
		picked, ok = w.drawFromPoolLocked(w.gd.LootPools.FlatPools["box"])
	case config.BehaviorPackFY:
		picked, ok = w.drawFromPoolLocked(w.gd.LootPools.FlatPools["fy"])
	case config.BehaviorPackVol1:
		if a.Player != nil && a.Player.OpenedVol1Pack {
			consumeOneItemStack(w, a, hotbarSlot, it)
			w.giveItemOrDropLocked(a, w.gd.NewItemBySpec(config.ItemSpec{Name: "乌黑的脸", Kind: "X", Effect: 1, Stack: 1}), fmt.Sprintf("重复开启百宝箱「%s」只开出了", origName))
			return
		}
		packMap := map[string]string{
			"p0P": "randomWP", "p0K": "randomWK", "p0G": "randomWG",
			"p0C": "randomWC", "p0D": "randomWD", "p0F": "randomWF",
			"p0O1": "randomO1", "p000": "random00", "p0AV": "randomO1",
		}
		poolID := "randomO1"
		for pfx, pid := range packMap {
			if strings.HasPrefix(origKind, pfx) {
				poolID = pid
				break
			}
		}
		tiers := w.gd.LootPools.TieredPools[poolID].Tiers
		dice := w.rng.Intn(1000) + 1
		tierKey := "antimeta"
		if dice <= 550 {
			tierKey = "itmlow"
		} else if dice <= 888 {
			tierKey = "itmmedium"
		} else if dice <= 995 {
			tierKey = "itmhigh"
		}
		picked, ok = w.drawFromPoolLocked(tiers[tierKey])
		if a.Player != nil {
			a.Player.OpenedVol1Pack = true
		}
	default: // present
		picked, ok = w.drawFromPoolLocked(w.gd.LootPools.FlatPools["present"])
	}

	consumeOneItemStack(w, a, hotbarSlot, it)
	if !ok {
		w.pushLog(a.ID, "loot", fmt.Sprintf("打开「%s」，但里面空空如也。", origName))
		return
	}
	w.giveItemOrDropLocked(a, picked, fmt.Sprintf("打开「%s」", origName))
}

func (w *SimWorld) useWhetstoneLocked(a *Actor, hotbarSlot int, stone *config.ItemSpec) {
	wep := a.Equipment["weapon"]
	if wep == nil || !strings.HasPrefix(wep.Kind, "WK") {
		w.pushLog(a.ID, "loot", "你未装备锐器（斩系武器），无法使用磨刀石。")
		return
	}
	if hasFlagToken(wep.Flags, "Z") || hasFlagToken(wep.Flags, "j") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」无法被磨刀石继续打磨改造。", wep.Name))
		return
	}
	eff := stone.Effect
	stoneName := stone.Name
	beh := stone.BehaviorID
	consumeOneItemStack(w, a, hotbarSlot, stone)

	if w.rng.Intn(100) >= 15 {
		wep.Effect += eff
		if !strings.Contains(wep.Name, "锋利的") && beh == config.BehaviorModWhetstone {
			wep.Name = "锋利的" + wep.Name
		}
		if beh == config.BehaviorModWhetSilence && !hasFlagToken(wep.Flags, "S") {
			wep.Flags = append(append([]string(nil), wep.Flags...), "S")
		}
		if (beh == config.BehaviorModWhetDark || strings.Contains(stoneName, "黑磨刀石")) && !hasFlagToken(wep.Flags, "N") {
			wep.Flags = append(append([]string(nil), wep.Flags...), "N")
		}
		_ = wep.Compile()
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」成功打磨，「%s」攻击力提升至 %d！", stoneName, wep.Name, wep.Effect))
		return
	}

	loss := (eff + 1) / 2
	wep.Effect -= loss
	if wep.Effect <= 0 {
		broken := wep.Name
		a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
		w.resetWeaponRuntimeLocked(a, "WN")
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」打磨失败，锐器「%s」不堪重负崩坏了！", stoneName, broken))
	} else {
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」打磨失误，「%s」攻击力下降至 %d。", stoneName, wep.Name, wep.Effect))
	}
}

func (w *SimWorld) useNailLocked(a *Actor, hotbarSlot int, nail *config.ItemSpec) {
	wep := a.Equipment["weapon"]
	if wep == nil || !strings.HasPrefix(wep.Kind, "WP") {
		w.pushLog(a.ID, "loot", "你未装备钝器（殴系武器），无法安装钉类改造。")
		return
	}
	if hasFlagToken(wep.Flags, "j") {
		w.pushLog(a.ID, "loot", "多重武器不能改造。")
		return
	}
	eff := nail.Effect
	nailName := nail.Name
	consumeOneItemStack(w, a, hotbarSlot, nail)

	if w.rng.Intn(100) >= 10 {
		wep.Effect += eff
		if strings.Contains(wep.Name, "棍棒") && !strings.Contains(wep.Name, "钉") {
			wep.Name = strings.Replace(wep.Name, "棍棒", "钉棍棒", 1)
		} else if !strings.Contains(wep.Name, "带钉") && !strings.Contains(wep.Name, "钉") {
			wep.Name = "带钉" + wep.Name
		}
		_ = wep.Compile()
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」改造成功，「%s」攻击力提升至 %d！", nailName, wep.Name, wep.Effect))
		return
	}

	loss := (eff + 1) / 2
	wep.Effect -= loss
	if wep.Effect <= 0 {
		broken := wep.Name
		a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
		w.resetWeaponRuntimeLocked(a, "WN")
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」安装失败，「%s」损坏了！", nailName, broken))
	} else {
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」安装失误，「%s」攻击力下降至 %d。", nailName, wep.Name, wep.Effect))
	}
}

func (w *SimWorld) useArmorPatchLocked(a *Actor, hotbarSlot int, patch *config.ItemSpec, eqSlot, slotLabel, verb string) {
	if a.Equipment == nil {
		w.pushLog(a.ID, "loot", fmt.Sprintf("你尚未装备%s。", slotLabel))
		return
	}
	eq := a.Equipment[eqSlot]
	if eq == nil || eq.Name == "" {
		w.pushLog(a.ID, "loot", fmt.Sprintf("你尚未装备%s。", slotLabel))
		return
	}
	if hasFlagToken(eq.Flags, "Z") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」结构过于特殊，无法使用「%s」补强。", eq.Name, patch.Name))
		return
	}
	gain := patch.Effect + w.rng.Intn(3)
	eq.Effect += gain
	pName := patch.Name
	consumeOneItemStack(w, a, hotbarSlot, patch)
	w.pushLog(a.ID, "loot", fmt.Sprintf("用「%s」给「%s」%s（+%d），防御力变为 %d！", pName, eq.Name, verb, gain, eq.Effect))
}

func (w *SimWorld) useSilencerLocked(a *Actor, hotbarSlot int, sil *config.ItemSpec) {
	wep := a.Equipment["weapon"]
	if wep == nil || (!strings.HasPrefix(wep.Kind, "WG") && !strings.HasPrefix(wep.Kind, "WJ")) {
		w.pushLog(a.ID, "loot", "你没有装备射系枪械，无法安装消音器。")
		return
	}
	if hasFlagToken(wep.Flags, "S") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」已经安装消音器，无需重复安装。", wep.Name))
		return
	}
	wep.Flags = append(append([]string(nil), wep.Flags...), "S")
	_ = wep.Compile()
	sName := sil.Name
	consumeOneItemStack(w, a, hotbarSlot, sil)
	w.pushLog(a.ID, "loot", fmt.Sprintf("成功为「%s」安装了「%s」（获得消音词条 S）！", wep.Name, sName))
}

var equipTargetSlotNames = map[int]string{
	-1: "weapon",
	-2: "body",
	-3: "head",
	-4: "arm",
	-5: "foot",
	-6: "accessory",
}

func (w *SimWorld) resolveTargetEquipOrBagLocked(a *Actor, targetSlot int) (*config.ItemSpec, string, bool) {
	if eqSlot, ok := equipTargetSlotNames[targetSlot]; ok {
		if a.Equipment == nil {
			return nil, "", false
		}
		eq := a.Equipment[eqSlot]
		if eq == nil || eq.Name == "" || (eqSlot == "weapon" && eq.Kind == "WN") {
			return nil, "", false
		}
		return eq, eqSlot, true
	}
	ptr, ok := w.bagSlotPtrLocked(a, targetSlot)
	return ptr, "", ok
}

func (w *SimWorld) useGemEnhanceLocked(a *Actor, hotbarSlot int, gem *config.ItemSpec, targetSlot int) {
	targetPtr, eqSlot, ok := w.resolveTargetEquipOrBagLocked(a, targetSlot)
	if !ok {
		w.pushLog(a.ID, "loot", "请在目标列表选定要强化的可强化装备（需含 Z/菁英词条）。")
		return
	}
	if !hasFlagToken(targetPtr.Flags, "Z") || strings.HasPrefix(targetPtr.BehaviorID, "mod_gem") || strings.Contains(targetPtr.Name, "宝石』") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」缺少精炼词条 (Z)，无法使用「%s」强化。", targetPtr.Name, gem.Name))
		return
	}

	curLv := 0
	if m := enhanceLevelRe.FindStringSubmatch(targetPtr.Name); len(m) == 2 {
		if lv, err := strconv.Atoi(m[1]); err == nil {
			curLv = lv
		}
	}
	isSoul := gem.BehaviorID == config.BehaviorModGemSoul
	if curLv >= 4 && !isSoul {
		w.pushLog(a.ID, "loot", "『祝福宝石』最多只能将装备强化至 [+4]！更高阶请使用『灵魂宝石』。")
		return
	}
	extraConsume := 0
	success := true
	if curLv == 3 && !isSoul {
		if gem.Stack >= 0 && gem.Stack < 2 {
			w.pushLog(a.ID, "loot", "将 [+3] 强化至 [+4] 需要至少 2 颗叠加的『祝福宝石』（2 颗 1/3 成功，3 颗必成）！")
			return
		}
		if gem.Stack == 2 {
			extraConsume = 1
			success = w.rng.Intn(3) == 0
		} else {
			extraConsume = 2
			success = true
		}
	} else if curLv >= 4 {
		success = w.rng.Intn(10*(curLv-2))+1 <= 10
	}

	gemName := gem.Name
	oldName := targetPtr.Name
	for i := 0; i < 1+extraConsume; i++ {
		if ptr, okGem := w.bagSlotPtrLocked(a, hotbarSlot); okGem {
			consumeOneItemStack(w, a, hotbarSlot, ptr)
		}
	}

	if success {
		nextLv := curLv + 1
		if len([]rune(oldName)) >= 30 {
			targetPtr.Name = "★破灭的中二之魂★"
			w.pushLog(a.ID, "combat", "「我是大魔王昆顿，就让我毁灭你的中二长名吧！」装备名被改写为「★破灭的中二之魂★」！")
		}
		if enhanceLevelRe.MatchString(targetPtr.Name) {
			targetPtr.Name = enhanceLevelRe.ReplaceAllString(targetPtr.Name, fmt.Sprintf("[+%d]", nextLv))
		} else {
			targetPtr.Name = fmt.Sprintf("%s[+%d]", targetPtr.Name, nextLv)
		}
		targetPtr.EnhanceLv = nextLv
		targetPtr.Effect = maxInt(1, int(math.Round(float64(targetPtr.Effect)*(1.5+0.1*float64(curLv)))))
		_ = targetPtr.Compile()
		if eqSlot == "weapon" {
			w.syncActorGunStateLocked(a)
		}
		w.pushLog(a.ID, "loot", fmt.Sprintf("『神圣的闪光照耀着眼睛』「%s」强化成功变为「%s」（效 %d）！", oldName, targetPtr.Name, targetPtr.Effect))
		return
	}

	if eqSlot != "" {
		if eqSlot == "weapon" {
			a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
			w.resetWeaponRuntimeLocked(a, "WN")
		} else {
			delete(a.Equipment, eqSlot)
		}
		seed := w.gd.NewGriefSeed()
		w.giveItemOrDropLocked(a, seed, fmt.Sprintf("强化「%s」碎裂", oldName))
	} else {
		*targetPtr = w.gd.NewGriefSeed()
	}
	w.pushLog(a.ID, "combat", fmt.Sprintf("强化碎裂！「%s」在「%s」的光芒中化作了「悲叹之种」。", oldName, gemName))
}

func (w *SimWorld) useAnyaRewardLocked(a *Actor, hotbarSlot int, anya *config.ItemSpec) {
	if a.Equipment == nil {
		w.pushLog(a.ID, "loot", "请先装备武器后再使用「武器师安雅的奖赏」。")
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Name == "" || wep.Kind == "WN" || wep.Effect <= 0 || wep.Stack == 0 {
		w.pushLog(a.ID, "loot", "请先装备有效武器后再使用「武器师安雅的奖赏」。")
		return
	}
	if hasFlagToken(wep.Flags, "j") {
		w.pushLog(a.ID, "loot", "多重武器不能改造。")
		return
	}

	itemName := anya.Name
	consumeOneItemStack(w, a, hotbarSlot, anya)

	bestPK := "WP"
	bestVal := -1
	for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
		v := 0
		if a.Proficiencies != nil {
			v = a.Proficiencies[pk]
		}
		if v > bestVal {
			bestVal = v
			bestPK = pk
		}
	}
	nowPK := w.equippedWeaponKey(a)
	subPK := ""
	if len(wep.Kind) >= 3 {
		subPK = "W" + string(wep.Kind[2])
	}
	isAdv := nowPK == "WJ" || nowPK == "WB"
	wgProf := 0
	if a.Proficiencies != nil {
		wgProf = a.Proficiencies["WG"]
	}
	nowProf := 0
	if a.Proficiencies != nil {
		nowProf = a.Proficiencies[nowPK]
	}
	subProf := 0
	if subPK != "" && a.Proficiencies != nil {
		subProf = a.Proficiencies[subPK]
	}
	canConvertKind := (!isAdv && nowProf != bestVal && (subPK == "" || (subPK != "WJ" && subPK != "WB" && subProf != bestVal))) ||
		(isAdv && wgProf < 1200)

	dice := w.rng.Intn(100)
	dice2 := w.rng.Intn(100)
	oldName := wep.Name
	gainHalf := (wep.Effect + 1) / 2
	kindChanged := false
	var desc string

	if canConvertKind && dice < 30 {
		suffix := ""
		if len(wep.Kind) > 2 {
			suffix = wep.Kind[2:]
		}
		wep.Kind = bestPK + suffix
		kindChanged = true
		desc = fmt.Sprintf("更改了「%s」的武器类别为【%s】！", oldName, wep.Kind)
	} else if wep.Stack > 0 && dice2 < 70 {
		wep.Stack += gainHalf
		desc = fmt.Sprintf("增强了「%s」的耐久（+%d -> %d）！", oldName, gainHalf, wep.Stack)
	} else {
		wep.Effect += gainHalf
		desc = fmt.Sprintf("提高了「%s」的攻击力（+%d -> %d）！", oldName, gainHalf, wep.Effect)
	}
	if !strings.Contains(wep.Name, "-改") {
		wep.Name += "-改"
	}
	_ = wep.Compile()
	if kindChanged {
		w.resetWeaponRuntimeLocked(a, w.equippedWeaponKey(a))
	} else {
		w.syncActorGunStateLocked(a)
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("使用了「%s」，%s", itemName, desc))
}

func (w *SimWorld) useSimianRewardLocked(a *Actor, hotbarSlot int, sim *config.ItemSpec) {
	if a.Equipment == nil {
		w.pushLog(a.ID, "loot", "请先装备武器后再使用「天然呆四面的奖赏」。")
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Name == "" || wep.Kind == "WN" || wep.Effect <= 0 || wep.Stack == 0 {
		w.pushLog(a.ID, "loot", "请先装备有效武器后再使用「天然呆四面的奖赏」。")
		return
	}
	if hasFlagToken(wep.Flags, "j") {
		w.pushLog(a.ID, "loot", "多重武器不能改造。")
		return
	}
	if hasFlagToken(wep.Flags, "O") {
		w.pushLog(a.ID, "loot", "进化武器不能改造。")
		return
	}
	consumeOneItemStack(w, a, hotbarSlot, sim)
	delta := maxInt(1, (wep.Effect+199)/200)
	if !strings.Contains(wep.Name, "-改") {
		wep.Name += "-改"
	}
	if wep.Stack > 0 {
		wep.Stack += delta
		_ = wep.Compile()
		w.syncActorGunStateLocked(a)
		w.pushLog(a.ID, "loot", fmt.Sprintf("召唤天然呆四面把玩「%s」，耐久 +%d（变为 %d）！", wep.Name, delta, wep.Stack))
	} else {
		wep.Effect += delta
		_ = wep.Compile()
		w.pushLog(a.ID, "loot", fmt.Sprintf("召唤天然呆四面把玩「%s」，攻击力 +%d（变为 %d）！", wep.Name, delta, wep.Effect))
	}
}

func (w *SimWorld) useRenameEquipLocked(a *Actor, hotbarSlot int, tagItem *config.ItemSpec, targetSlot int, newName string) {
	clean := strings.TrimSpace(newName)
	runes := []rune(clean)
	if len(runes) == 0 {
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」时请先输入想要变更的新名称。", tagItem.Name))
		return
	}
	if len(runes) > 24 {
		clean = string(runes[:24])
	}
	targetPtr, _, ok := w.resolveTargetEquipOrBagLocked(a, targetSlot)
	if !ok || !IsEquipmentKind(targetPtr.Kind) {
		w.pushLog(a.ID, "loot", "请指定一件武器或防具进行更名。")
		return
	}
	oldName := targetPtr.Name
	targetPtr.Name = clean
	_ = targetPtr.Compile()
	consumeOneItemStack(w, a, hotbarSlot, tagItem)
	w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」发出共鸣，「%s」已改名为「%s」！", tagItem.Name, oldName, clean))
}

func (w *SimWorld) usePoisonLocked(a *Actor, hotbarSlot int, poison *config.ItemSpec, targetBagSlot int) {
	foodPtr, ok := w.bagSlotPtrLocked(a, targetBagSlot)
	if !ok {
		w.pushLog(a.ID, "loot", "请在背包内选择一个恢复类食物/饮料槽位进行下毒。")
		return
	}
	if !strings.HasPrefix(foodPtr.Kind, "H") && !strings.HasPrefix(foodPtr.Kind, "P") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」(%s) 不是可食用补给品，无法掺入毒药。", foodPtr.Name, foodPtr.Kind))
		return
	}
	if strings.HasPrefix(foodPtr.Kind, "H") {
		foodPtr.Kind = "P" + foodPtr.Kind[1:]
	}
	foodPtr.Meta = fmt.Sprintf("poisoner:%d:%s", a.ID, a.Name)
	_ = foodPtr.Compile()
	consumeOneItemStack(w, a, hotbarSlot, poison)
	w.pushLog(a.ID, "loot", fmt.Sprintf("小心翼翼地将「%s」掺入了 [%d]「%s」中（类别已变为 %s）。", poison.Name, targetBagSlot, foodPtr.Name, foodPtr.Kind))
}

func (w *SimWorld) useRadarLocked(a *Actor, hotbarSlot int, radar *config.ItemSpec) {
	if radar.Effect <= 0 {
		w.pushLog(a.ID, "system", fmt.Sprintf("「%s」电量耗尽，请寻找「电池 / 探测器电池」充电。", radar.Name))
		return
	}
	// Ion storm (weather 14) has 50% scramble chance (matching item2.func.php:188)
	if w.Match.WeatherID == 14 && w.rng.Intn(2) == 1 {
		radar.Effect--
		w.pushLog(a.ID, "system", "受到【离子暴】电磁干扰，探测仪器未能显示目标信号……")
		return
	}

	radar.Effect--
	isWide := (radar.Params != nil && radar.Params.ScanWide) || radar.Meta == "2" || hasFlagToken(radar.Flags, "2") || strings.Contains(radar.Name, "广域")
	var markers []protocol.RadarMarkerView
	mapPlayerCounts := make(map[int]int)
	mapNpcCounts := make(map[int]int)

	for _, other := range w.actors {
		if !other.Alive || other.ID == a.ID {
			continue
		}
		if !isWide && other.MapID != a.MapID {
			continue
		}
		mz := w.zones[other.MapID]
		if mz == nil || (mz.Meta.Restricted && other.MapID != a.MapID) {
			continue
		}
		kind := "npc"
		isBoss := false
		if !other.IsBot {
			kind = "player"
			mapPlayerCounts[other.MapID]++
		} else {
			if other.Tier == "boss" || other.Tier == "artisan" {
				kind = "boss"
				isBoss = true
			}
			mapNpcCounts[other.MapID]++
		}
		if other.MapID == a.MapID || isWide {
			markers = append(markers, protocol.RadarMarkerView{
				ID:      other.ID,
				Name:    other.Name,
				Kind:    kind,
				X:       other.X,
				Y:       other.Y,
				MapID:   other.MapID,
				MapName: mz.Meta.Name,
				IsBoss:  isBoss,
			})
		}
	}

	if a.Player != nil {
		a.Player.RadarLeftSec = 5.0
		a.Player.RadarMarkers = markers
	}

	if isWide {
		var parts []string
		for _, mid := range w.zoneOrder {
			mz := w.zones[mid]
			if mz == nil || mz.Meta.Restricted {
				continue
			}
			pc, nc := mapPlayerCounts[mid], mapNpcCounts[mid]
			if pc > 0 || nc > 0 {
				parts = append(parts, fmt.Sprintf("%s(玩家%d/NPC%d)", mz.Meta.Name, pc, nc))
			}
		}
		w.pushLog(a.ID, "system", fmt.Sprintf("使用「%s」广域扫描完毕（剩余电力 %d）：%s",
			radar.Name, radar.Effect, strings.Join(parts, " · ")))
	} else {
		pc, nc := mapPlayerCounts[a.MapID], mapNpcCounts[a.MapID]
		w.pushLog(a.ID, "system", fmt.Sprintf("使用「%s」雷达扫描当前区域（剩余电力 %d）：探测到 玩家 %d 名、NPC %d 名，已在右上角小地图标记 5 秒！",
			radar.Name, radar.Effect, pc, nc))
	}
}

func (w *SimWorld) useBatteryLocked(a *Actor, hotbarSlot int, bat *config.ItemSpec) {
	const elecCap = 10
	batKind := ""
	if len(bat.Kind) >= 2 && bat.Kind[0] == 'B' {
		batKind = "E" + string(bat.Kind[1])
	}
	chargeAmt := maxInt(1, bat.Effect)
	for i := range a.Inventory {
		if i == hotbarSlot-2 {
			continue
		}
		dev := &a.Inventory[i]
		if dev.Name == "" || !strings.HasPrefix(dev.Kind, "E") || dev.BehaviorID == config.BehaviorDeferredStory || dev.EffectiveOriginName() == "七彩水晶球" {
			continue
		}
		if bat.Kind == "BR" && !strings.HasPrefix(dev.Kind, "ER") {
			continue
		}
		if batKind != "" && bat.Kind != "BE" && !strings.HasPrefix(dev.Kind, batKind) {
			continue
		}
		if dev.Effect >= elecCap {
			continue
		}
		dev.Effect = minInt(elecCap, dev.Effect+chargeAmt)
		consumeOneItemStack(w, a, hotbarSlot, bat)
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用电池为「%s」充入 +%d 电力（当前 %d/%d）。", dev.Name, chargeAmt, dev.Effect, elecCap))
		return
	}
	w.pushLog(a.ID, "loot", "包裹里没有可充电或电量未满的电子仪器 (ER/EE)。")
}

func (w *SimWorld) useMobilePCLocked(a *Actor, hotbarSlot int, pc *config.ItemSpec) {
	if pc.Effect <= 0 {
		w.pushLog(a.ID, "system", fmt.Sprintf("「%s」已经没电，请寻找「电池」充电。", pc.Name))
		return
	}
	pcName := pc.Name
	pc.Effect--
	remPower := pc.Effect

	hackDice := w.rng.Intn(100)
	if hackDice < 40 {
		already := w.Match.Hacked
		w.Match.Hacked = true
		if already {
			w.pushLog(a.ID, "system", fmt.Sprintf("成功再次连入禁区控制系统！全图禁区封锁维持解除状态（剩余电力 %d）。", remPower))
		} else {
			w.pushLog(a.ID, "system", fmt.Sprintf("入侵禁区控制系统成功！全图全部禁区（含无月之影商店区等原禁区）已被解除！（剩余电力 %d）", remPower))
			w.broadcastGlobalLog("broadcast", fmt.Sprintf("【禁区解除】「%s」使用「%s」成功黑入系统！全部禁区封锁（包含商店禁区）现已解除！", a.Name, pcName))
		}
	} else {
		w.pushLog(a.ID, "system", fmt.Sprintf("使用「%s」尝试入侵禁区控制系统失败了……（消耗 1 点电力，剩余 %d 点）", pcName, remPower))
	}

	firewallDice := w.rng.Intn(100)
	if firewallDice < 5 {
		w.clearBagSlotLocked(a, hotbarSlot)
		w.pushLog(a.ID, "combat", fmt.Sprintf("由于操作触发禁区防火墙，「%s」被远程锁定并烧毁！幸好本人位置未暴露。", pcName))
		return
	}
	if firewallDice < 8 {
		w.clearBagSlotLocked(a, hotbarSlot)
		w.pushLog(a.ID, "combat", "“小心隔墙有耳哦。”——林无月！你擅自入侵禁区控制系统，遭到系统远程反击消灭！")
		a.HP = 0
		a.Alive = false
		if a.Player != nil {
			a.Player.Eliminated = true
		}
		w.spawnCorpseLocked(a)
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【战况快报】「%s」擅自使用%s入侵禁区系统，被防火墙远程反制消灭！", a.Name, pcName))
		w.recountPlayersLocked()
		return
	}
	if remPower <= 0 {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」电量已耗尽（保留在背包内，可使用电池补充电力）。", pcName))
	}
}

func (w *SimWorld) useSongMaxLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	gain := maxInt(1, it.Effect)
	a.MaxSS += gain
	a.SS += gain
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	w.pushLog(a.ID, "loot", fmt.Sprintf("使用了「%s」，增加了 +%d 点歌魂上限与当前歌魂（当前 %d/%d）！", name, gain, a.SS, a.MaxSS))
}

func (w *SimWorld) useSongHealLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a.SS >= a.MaxSS {
		w.pushLog(a.ID, "loot", fmt.Sprintf("你的歌魂已满（%d/%d），不需要恢复。", a.SS, a.MaxSS))
		return
	}
	oldSS := a.SS
	a.SS = minInt(a.MaxSS, a.SS+maxInt(1, it.Effect))
	gain := a.SS - oldSS
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	w.pushLog(a.ID, "loot", fmt.Sprintf("使用了「%s」，恢复了 +%d 点歌魂（当前 %d/%d）！", name, gain, a.SS, a.MaxSS))
}

func (w *SimWorld) useSkillBookVSLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	a.SkillPoints++
	if a.Proficiencies == nil {
		a.Proficiencies = make(map[string]int)
	}
	for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
		a.Proficiencies[pk] += 20
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("精读秘传典籍「%s」，全系熟练度 +20、可用技能点 +1（当前 %d 点）！", name, a.SkillPoints))
}

func (w *SimWorld) useMirrorLocked(a *Actor, it *config.ItemSpec) {
	if it.EffectiveOriginName() == "人品探测器" {
		w.pushLog(a.ID, "system", fmt.Sprintf("滴滴~「你的 RP 值为 %d，总之祝你好运。」", a.RP))
		return
	}
	msg := "你的脸看起来十分白皙。"
	switch {
	case a.RP >= 5500:
		msg = "水镜中已经黑的如墨一般了。希望你的心理准备还足够……"
	case a.RP >= 1200:
		msg = "你的脸已经和黑炭差不多了，最近要当心！"
	case a.RP >= 550:
		msg = "你的脸上貌似笼罩着一层黑雾。"
	case a.RP >= 200:
		msg = "你的脸看起来略微有点黑。"
	case a.RP < 0:
		msg = "你的脸在清澈的水镜中散发着微光（RP 为负）。"
	}
	w.pushLog(a.ID, "system", fmt.Sprintf("【仪水镜】水面上映出了你的脸（RP %d）：%s", a.RP, msg))
}

func (w *SimWorld) useWaterLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	consumeOneItemStack(w, a, hotbarSlot, it)
	dice := w.rng.Intn(20) + 1
	switch {
	case dice < 5:
		w.pushLog(a.ID, "loot", "你一口喝干了「风祭河水」，不过好像什么都没有发生！")
	case dice < 12:
		a.RP = maxInt(0, a.RP-10*dice)
		w.pushLog(a.ID, "loot", fmt.Sprintf("喝下「风祭河水」，感觉身体轻松了一点（RP 降至 %d）。", a.RP))
	default:
		a.RP = 0
		if a.Proficiencies == nil {
			a.Proficiencies = make(map[string]int)
		}
		for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
			a.Proficiencies[pk] = maxInt(a.Proficiencies[pk], 100)
		}
		w.pushLog(a.ID, "loot", "喝下「风祭河水」，感觉整个人都被救济了！RP 归零且全系熟练度升至至少 100！")
	}
}

func (w *SimWorld) useFruitKnifeLocked(a *Actor, hotbarSlot int, knife *config.ItemSpec) {
	for i := range a.Inventory {
		if i == hotbarSlot-2 {
			continue
		}
		cand := &a.Inventory[i]
		if !cand.IsFruitItem() {
			continue
		}
		oldFruit := cand.Name
		if a.Proficiencies != nil && a.Proficiencies["WK"] >= 120 {
			cand.Name = "★残骸★"
			cand.OriginName = "★残骸★"
			cand.Effect = maxInt(1, cand.Effect*(2+w.rng.Intn(3)))
			cand.Stack = maxInt(1, cand.Stack*(3+w.rng.Intn(3)))
			cand.Flags = nil
			cand.Meta = ""
			if cand.Params != nil {
				cand.Params.IsFruit = false
			}
			_ = cand.Compile()
			w.pushLog(a.ID, "loot", fmt.Sprintf("你用「水果刀」娴熟地削皮，「%s」竟变成了「★残骸★」(%s 效%d/耐%d)！", oldFruit, cand.Kind, cand.Effect, cand.Stack))
		} else {
			cand.Name = oldFruit + "皮"
			cand.Kind = "TN"
			cand.Stack = maxInt(1, cand.Stack*(2+w.rng.Intn(3)))
			cand.Flags = nil
			cand.Meta = ""
			cand.BehaviorID = config.BehaviorUtilTrapDeploy
			if cand.Params != nil {
				cand.Params.IsFruit = false
			}
			_ = cand.Compile()
			w.pushLog(a.ID, "loot", fmt.Sprintf("想给「%s」削皮却太笨拙，只剩一堆「%s」(陷阱)！", oldFruit, cand.Name))
		}
		if a.Proficiencies == nil {
			a.Proficiencies = make(map[string]int)
		}
		a.Proficiencies["WK"]++
		if w.rng.Intn(5) == 0 {
			kName := knife.Name
			w.clearBagSlotLocked(a, hotbarSlot)
			w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」变钝崩刃，无法继续使用了。", kName))
		}
		return
	}
	w.pushLog(a.ID, "loot", "包裹里没有可以削皮的水果类物品。")
}

func (w *SimWorld) useWeatherControllerLocked(a *Actor, hotbarSlot int, dev *config.ItemSpec) {
	devName := dev.Name
	oldW := w.Match.WeatherID
	if oldW >= 14 && oldW <= 18 {
		consumeOneItemStack(w, a, hotbarSlot, dev)
		w.pushLog(a.ID, "system", fmt.Sprintf("使用「%s」，但极端天象导致天气并未发生变化！", devName))
		return
	}
	nextW := w.rng.Intn(14)
	if dev.Params != nil && dev.Params.WeatherID != nil {
		wid := *dev.Params.WeatherID
		switch {
		case wid == 98:
			nextW = 10 + w.rng.Intn(4)
		case wid == 96:
			nextW = 8 + w.rng.Intn(2)
		case wid == 97 || wid == 99:
			nextW = w.rng.Intn(14)
		case wid == 0 || wid == 1:
			nextW = 0
		case wid >= 2 && wid <= 13:
			nextW = wid
		}
	} else {
		switch {
		case devName == "天候棒":
			nextW = 10 + w.rng.Intn(4)
		case strings.Contains(devName, "驱云"):
			nextW = 0
		case strings.Contains(devName, "造雾"):
			nextW = 8 + w.rng.Intn(2)
		case strings.Contains(devName, "冰雹"):
			nextW = 13
		case strings.Contains(devName, "暴风雪"):
			nextW = 12
		case strings.Contains(devName, "瘴气"):
			nextW = 10
		case strings.Contains(devName, "龙卷风"):
			nextW = 11
		}
	}
	w.Match.WeatherID = nextW
	consumeOneItemStack(w, a, hotbarSlot, dev)
	w.pushLog(a.ID, "system", fmt.Sprintf("启动了「%s」，当前天气转变为【%s】！", devName, WeatherName(nextW)))
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【气象异变】「%s」使用「%s」，战场天气突变为了【%s】！", a.Name, devName, WeatherName(nextW)))
}

func (w *SimWorld) useDivineLotLocked(a *Actor, hotbarSlot int, lot *config.ItemSpec) {
	dice := w.rng.Intn(100)
	consumeOneItemStack(w, a, hotbarSlot, lot)

	applyDelta := func(upBound int, good bool) {
		dhp := w.rng.Intn(upBound + 1)
		datt := w.rng.Intn(upBound + 1)
		ddef := w.rng.Intn(upBound + 1)
		if good {
			a.MaxHP += dhp
			a.HP += dhp
			a.BaseAtt += datt
			a.BaseDef += ddef
			w.pushLog(a.ID, "system", fmt.Sprintf("抽取「御神签」：【命+%d / 攻+%d / 防+%d】！", dhp, datt, ddef))
			return
		}
		if a.HP-dhp <= 0 {
			dhp = maxInt(0, a.HP-1)
		}
		a.HP -= dhp
		a.MaxHP = maxInt(1, a.MaxHP-dhp)
		a.BaseAtt = maxInt(1, a.BaseAtt-datt)
		a.BaseDef = maxInt(1, a.BaseDef-ddef)
		w.pushLog(a.ID, "system", fmt.Sprintf("抽取「御神签」：凶兆降临【命-%d / 攻-%d / 防-%d】！", dhp, datt, ddef))
	}

	switch {
	case dice < 20:
		w.pushLog(a.ID, "system", "御神签显示：【大吉】！要有什么好事发生了！")
		applyDelta(5, true)
	case dice < 40:
		w.pushLog(a.ID, "system", "御神签显示：【中吉】！感觉还不错！")
		applyDelta(3, true)
	case dice < 60:
		w.pushLog(a.ID, "system", "御神签显示：【小吉】。")
		applyDelta(1, true)
	case dice < 80:
		w.pushLog(a.ID, "system", "御神签显示：【凶】……")
		applyDelta(1, false)
	default:
		w.pushLog(a.ID, "system", "御神签显示：【大凶】！总觉得可怕的事要发生了！")
		applyDelta(3, false)
	}
}

func (w *SimWorld) useCorpseSweepLocked(a *Actor, hotbarSlot int, fish *config.ItemSpec) {
	cleared := 0
	for _, z := range w.zones {
		for cid := range z.Corpses {
			delete(z.Corpses, cid)
			cleared++
		}
	}
	consumeOneItemStack(w, a, hotbarSlot, fish)
	w.pushLog(a.ID, "loot", fmt.Sprintf("使用了「%s」，一阵怪风吹走了战场上的 %d 具尸体！", fish.Name, cleared))
}

func (w *SimWorld) useDeployTrapLocked(a *Actor, hotbarSlot int, trapItem *config.ItemSpec) {
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	if z.Traps == nil {
		z.Traps = make(map[uint64]*Trap)
	}
	tk := strings.Replace(trapItem.Kind, "TN", "TO", 1)
	if tk == trapItem.Kind {
		tk = "TO"
	}
	tid := w.allocID()
	z.Traps[tid] = &Trap{
		ID:        tid,
		OwnerID:   a.ID,
		OwnerName: a.Name,
		Name:      trapItem.Name,
		Kind:      tk,
		Effect:    trapItem.Effect,
		X:         a.X,
		Y:         a.Y,
		RadiusM:   TrapTriggerRadiusM,
		Flags:     append([]string(nil), trapItem.Flags...),
	}
	if a.Player != nil {
		a.Player.TrapImmuneLeft = TrapTriggerImmuneSec
	}
	name := trapItem.Name
	consumeOneItemStack(w, a, hotbarSlot, trapItem)
	w.pushLog(a.ID, "combat", fmt.Sprintf("你在脚下埋设了陷阱「%s」（1m 伤害圈，1.5s 触发保护内请远离）。", name))
}

func (w *SimWorld) applyDiminishingStatOrBookLocked(a *Actor, it *config.ItemSpec) bool {
	switch it.BehaviorID {
	case config.BehaviorStatAtt:
		gain := calcDiminishingBoost(w, a.BaseAtt, 500, 2500, it.Effect, 5)
		a.BaseAtt = maxInt(1, a.BaseAtt+gain)
		w.pushLog(a.ID, "loot", fmt.Sprintf("服用「%s」，基础攻击力 %+d（当前 %d）！", it.Name, gain, a.BaseAtt))
		return true
	case config.BehaviorStatDef:
		gain := calcDiminishingBoost(w, a.BaseDef, 500, 2500, it.Effect, 5)
		a.BaseDef = maxInt(1, a.BaseDef+gain)
		w.pushLog(a.ID, "loot", fmt.Sprintf("服用「%s」，基础防御力 %+d（当前 %d）！", it.Name, gain, a.BaseDef))
		return true
	case config.BehaviorStatMHP:
		a.MaxHP += it.Effect
		a.HP = minInt(a.MaxHP, a.HP+it.Effect)
		w.pushLog(a.ID, "loot", fmt.Sprintf("服用「%s」，生命与最大生命 +%d！", it.Name, it.Effect))
		return true
	case config.BehaviorStatMSP:
		a.MaxSP += it.Effect
		a.SP = minInt(a.MaxSP, a.SP+it.Effect)
		w.pushLog(a.ID, "loot", fmt.Sprintf("服用「%s」，体力与最大体力 +%d！", it.Name, it.Effect))
		return true
	case config.BehaviorStatAllProf, config.BehaviorBookProf:
		return w.applyProficiencyBookLocked(a, it)
	default:
		return false
	}
}

func calcDiminishingBoost(w *SimWorld, curVal, minThresh, limitThresh, itemEff, diceSpan int) int {
	var gain int
	if curVal < minThresh {
		gain = itemEff
	} else if curVal < limitThresh {
		ratio := 1.0 - float64(curVal-minThresh)/float64(limitThresh-minThresh)
		gain = int(math.Round(float64(itemEff) * ratio))
	}
	if gain < diceSpan {
		dice := w.rng.Intn(diceSpan*2+1) - diceSpan
		if gain < dice {
			gain = -dice
		}
	}
	return gain
}

func (w *SimWorld) applyProficiencyBookLocked(a *Actor, it *config.ItemSpec) bool {
	if a.Proficiencies == nil {
		a.Proficiencies = make(map[string]int)
	}
	const skillMin = 100
	const skillLimit = 380
	kind := it.Kind
	if kind == "VV" || strings.HasPrefix(kind, "MV") {
		sum := 0
		for _, k := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
			sum += a.Proficiencies[k]
		}
		gain := calcDiminishingBoost(w, sum, skillMin*5, skillLimit*5, it.Effect, 10)
		for _, k := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
			a.Proficiencies[k] = maxInt(0, a.Proficiencies[k]+gain)
		}
		w.pushLog(a.ID, "loot", fmt.Sprintf("使用「%s」，全系熟练度 %+d！", it.Name, gain))
		return true
	}

	profKeyMap := map[string]string{
		"VP": "WP", "VK": "WK", "VG": "WG", "VC": "WC", "VD": "WD", "VF": "WF",
	}
	profNameMap := map[string]string{
		"WP": "殴系", "WK": "斩系", "WG": "射系", "WC": "投系", "WD": "爆系", "WF": "灵系",
	}
	pk, ok := profKeyMap[kind]
	if !ok {
		return false
	}
	gain := calcDiminishingBoost(w, a.Proficiencies[pk], skillMin, skillLimit, it.Effect, 10)
	a.Proficiencies[pk] = maxInt(0, a.Proficiencies[pk]+gain)
	w.pushLog(a.ID, "loot", fmt.Sprintf("研读「%s」，%s熟练度 %+d（当前 %d）！", it.Name, profNameMap[pk], gain, a.Proficiencies[pk]))
	return true
}
