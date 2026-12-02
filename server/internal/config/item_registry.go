package config

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
)

// Canonical item behavior IDs keep special item handling clean and decoupled
// from raw localized item names across maps, shops, and loot pools.
const (
	BehaviorNone            = "passive_misc"
	BehaviorEquip           = "equip"
	BehaviorAmmo            = "ammo"
	BehaviorBandage         = "bandage"
	BehaviorHealHP          = "heal_hp"
	BehaviorHealSP          = "heal_sp"
	BehaviorHealBoth        = "heal_both"
	BehaviorHealAilment     = "heal_ailment"
	BehaviorPoisonFood      = "poison_food"
	BehaviorStatAtt         = "stat_att"
	BehaviorStatDef         = "stat_def"
	BehaviorStatMHP         = "stat_mhp"
	BehaviorStatMSP         = "stat_msp"
	BehaviorStatAllProf     = "stat_all_prof"
	BehaviorStatExp         = "stat_exp"
	BehaviorBookProf        = "book_prof"
	BehaviorPackInitWep     = "pack_init_wep"
	BehaviorPackInitEquip   = "pack_init_equip"
	BehaviorPackInitItem    = "pack_init_item"
	BehaviorPackBox         = "pack_box"
	BehaviorPackPresent     = "pack_present"
	BehaviorPackVol1        = "pack_vol1"
	BehaviorPackYGO         = "pack_ygo"
	BehaviorPackFY          = "pack_fy"
	BehaviorModWhetstone    = "mod_whetstone"
	BehaviorModWhetDark     = "mod_whetstone_dark"
	BehaviorModWhetSilence  = "mod_whetstone_silence"
	BehaviorModNail         = "mod_nail"
	BehaviorModNeedle       = "mod_needle"
	BehaviorModButton       = "mod_button"
	BehaviorModSilencer     = "mod_silencer"
	BehaviorModGemBless     = "mod_gem_bless"
	BehaviorModGemSoul      = "mod_gem_soul"
	BehaviorModAnya         = "mod_anya"
	BehaviorModSimian       = "mod_simian"
	BehaviorModRenameEquip  = "mod_rename_equip"
	BehaviorUtilPoison      = "util_poison"
	BehaviorUtilRadar       = "util_radar"
	BehaviorUtilMobilePC    = "util_mobile_pc"
	BehaviorUtilBattery     = "util_battery"
	BehaviorUtilWeather     = "util_weather"
	BehaviorUtilMinesweeper = "util_minesweeper"
	BehaviorUtilDivine      = "util_divine"
	BehaviorUtilCorpseSweep = "util_corpse_sweep"
	BehaviorUtilTrapDeploy  = "util_trap_deploy"
	BehaviorUtilHintNote    = "util_hint_note"
	BehaviorUtilAnyaIce     = "util_anya_ice"
	BehaviorUtilMirror      = "util_mirror"
	BehaviorUtilWater       = "util_water"
	BehaviorUtilKnife       = "util_knife"
	BehaviorUtilSongMax     = "util_song_max"
	BehaviorUtilSongHeal    = "util_song_heal"
	BehaviorUtilSkillBookVS = "book_vs"
	BehaviorDeferredStory   = "story_deferred"
)

// ItemBehaviorMeta describes how an item behaves when activated from the hotbar or bag.
type ItemBehaviorMeta struct {
	BehaviorID    string
	DefaultItemID string
	NeedsTarget   bool
	TargetKind    string // "" | "food" | "gem_equip" | "rename_item"
}

var exactSpecialNameMap = map[string]string{
	"磨刀石":           BehaviorModWhetstone,
	"埃克法-融炼-磨刀石":    BehaviorModWhetstone,
	"贤者之磨刀石":        BehaviorModWhetstone,
	"黑磨刀石":          BehaviorModWhetDark,
	"沉默磨刀石":         BehaviorModWhetSilence,
	"钉":             BehaviorModNail,
	"钢钉":            BehaviorModNail,
	"埃克法-冰凌-钉":      BehaviorModNail,
	"针线包":           BehaviorModNeedle,
	"纽扣":            BehaviorModButton,
	"消音器":           BehaviorModSilencer,
	"『祝福宝石』":        BehaviorModGemBless,
	"『灵魂宝石』":        BehaviorModGemSoul,
	"武器师安雅的奖赏":      BehaviorModAnya,
	"天然呆四面的奖赏":      BehaviorModSimian,
	"安雅人体冰雕":        BehaviorUtilAnyaIce,
	"残响兵器":          BehaviorModRenameEquip,
	"超臆想时空":         BehaviorModRenameEquip,
	"毒药":            BehaviorUtilPoison,
	"御神签":           BehaviorUtilDivine,
	"凸眼鱼":           BehaviorUtilCorpseSweep,
	"移动PC":          BehaviorUtilMobilePC,
	"仪水镜":           BehaviorUtilMirror,
	"人品探测器":         BehaviorUtilMirror,
	"风祭河水":          BehaviorUtilWater,
	"水果刀":           BehaviorUtilKnife,
	"■DeathNote■":   BehaviorDeferredStory,
	"✦NPC钥匙·一阶段":    BehaviorDeferredStory,
	"✦✦NPC钥匙·二阶段":   BehaviorDeferredStory,
	"✦种火定点移位装置✦":   BehaviorDeferredStory,
	"✦种火钥匙":         BehaviorDeferredStory,
	"✦钥匙碎片":         BehaviorDeferredStory,
	"装有H173的注射器":    BehaviorDeferredStory,
	"调制解调器":         BehaviorDeferredStory,
	"奇怪的按钮":         BehaviorDeferredStory,
}

func slugItemID(prefix, name, kind string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(kind))
	_, _ = h.Write([]byte{':'})
	_, _ = h.Write([]byte(name))
	return fmt.Sprintf("%s_%08x", prefix, h.Sum32())
}

// ResolveItemBehavior maps an ItemSpec onto a canonical BehaviorID and targeting metadata.
func ResolveItemBehavior(it *ItemSpec) ItemBehaviorMeta {
	if it == nil {
		return ItemBehaviorMeta{BehaviorID: BehaviorNone}
	}
	name := strings.TrimSpace(it.Name)
	kind := strings.TrimSpace(it.Kind)

	// 1. Check deferred/story items by prefix/kind first
	if strings.HasPrefix(kind, "ZA") || strings.HasPrefix(kind, "ZB") || strings.HasPrefix(kind, "🎆") {
		return ItemBehaviorMeta{BehaviorID: BehaviorDeferredStory, DefaultItemID: slugItemID("story", name, kind)}
	}
	if strings.HasPrefix(kind, "EE") {
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilMobilePC, DefaultItemID: slugItemID("pc", name, kind)}
	}
	if strings.HasPrefix(kind, "VS") {
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilSkillBookVS, DefaultItemID: slugItemID("vs", name, kind)}
	}
	if strings.HasPrefix(kind, "HM") {
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilSongMax, DefaultItemID: slugItemID("hm", name, kind)}
	}
	if strings.HasPrefix(kind, "HT") {
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilSongHeal, DefaultItemID: slugItemID("ht", name, kind)}
	}
	if strings.HasPrefix(name, "提示纸条") {
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilHintNote, DefaultItemID: slugItemID("note", name, kind)}
	}
	if strings.HasPrefix(name, "溶剂SCP-294") {
		return ItemBehaviorMeta{BehaviorID: BehaviorDeferredStory, DefaultItemID: slugItemID("story", name, kind)}
	}
	if id, ok := exactSpecialNameMap[name]; ok {
		meta := ItemBehaviorMeta{BehaviorID: id, DefaultItemID: slugItemID(id, name, kind)}
		switch id {
		case BehaviorUtilPoison:
			meta.NeedsTarget = true
			meta.TargetKind = "food"
		case BehaviorModGemBless, BehaviorModGemSoul:
			meta.NeedsTarget = true
			meta.TargetKind = "gem_equip"
		case BehaviorModRenameEquip:
			meta.NeedsTarget = true
			meta.TargetKind = "rename_item"
		}
		return meta
	}

	// 2. Kind-prefix classification
	switch {
	case strings.Contains(name, "绷带"):
		return ItemBehaviorMeta{BehaviorID: BehaviorBandage, DefaultItemID: slugItemID("band", name, kind)}
	case strings.HasPrefix(kind, "W") || strings.HasPrefix(kind, "D") || strings.HasPrefix(kind, "A") || strings.HasPrefix(kind, "ss"):
		return ItemBehaviorMeta{BehaviorID: BehaviorEquip, DefaultItemID: slugItemID("eq", name, kind)}
	case strings.HasPrefix(kind, "G"):
		return ItemBehaviorMeta{BehaviorID: BehaviorAmmo, DefaultItemID: slugItemID("ammo", name, kind)}
	case strings.HasPrefix(kind, "HH"):
		return ItemBehaviorMeta{BehaviorID: BehaviorHealHP, DefaultItemID: slugItemID("hh", name, kind)}
	case strings.HasPrefix(kind, "HS"):
		return ItemBehaviorMeta{BehaviorID: BehaviorHealSP, DefaultItemID: slugItemID("hs", name, kind)}
	case strings.HasPrefix(kind, "HB") || strings.HasPrefix(kind, "HR"):
		return ItemBehaviorMeta{BehaviorID: BehaviorHealBoth, DefaultItemID: slugItemID("hb", name, kind)}
	case strings.HasPrefix(kind, "PH") || strings.HasPrefix(kind, "PS") || strings.HasPrefix(kind, "PB") || strings.HasPrefix(kind, "PR") || kind == "P":
		return ItemBehaviorMeta{BehaviorID: BehaviorPoisonFood, DefaultItemID: slugItemID("pf", name, kind)}
	case strings.HasPrefix(kind, "C"):
		return ItemBehaviorMeta{BehaviorID: BehaviorHealAilment, DefaultItemID: slugItemID("cure", name, kind)}
	case strings.HasPrefix(kind, "MA"):
		return ItemBehaviorMeta{BehaviorID: BehaviorStatAtt, DefaultItemID: slugItemID("ma", name, kind)}
	case strings.HasPrefix(kind, "MD"):
		return ItemBehaviorMeta{BehaviorID: BehaviorStatDef, DefaultItemID: slugItemID("md", name, kind)}
	case strings.HasPrefix(kind, "MH"):
		return ItemBehaviorMeta{BehaviorID: BehaviorStatMHP, DefaultItemID: slugItemID("mh", name, kind)}
	case strings.HasPrefix(kind, "MS"):
		return ItemBehaviorMeta{BehaviorID: BehaviorStatMSP, DefaultItemID: slugItemID("ms", name, kind)}
	case strings.HasPrefix(kind, "MV"):
		return ItemBehaviorMeta{BehaviorID: BehaviorStatAllProf, DefaultItemID: slugItemID("mv", name, kind)}
	case strings.HasPrefix(kind, "ME"):
		return ItemBehaviorMeta{BehaviorID: BehaviorStatExp, DefaultItemID: slugItemID("me", name, kind)}
	case kind == "VP" || kind == "VK" || kind == "VG" || kind == "VC" || kind == "VD" || kind == "VF" || kind == "VV":
		return ItemBehaviorMeta{BehaviorID: BehaviorBookProf, DefaultItemID: slugItemID("book", name, kind)}
	case strings.HasPrefix(kind, "p1W"):
		return ItemBehaviorMeta{BehaviorID: BehaviorPackInitWep, DefaultItemID: "pack_p1w"}
	case strings.HasPrefix(kind, "p1E"):
		return ItemBehaviorMeta{BehaviorID: BehaviorPackInitEquip, DefaultItemID: "pack_p1e"}
	case strings.HasPrefix(kind, "p1I"):
		return ItemBehaviorMeta{BehaviorID: BehaviorPackInitItem, DefaultItemID: "pack_p1i"}
	case strings.HasPrefix(kind, "p0"):
		return ItemBehaviorMeta{BehaviorID: BehaviorPackVol1, DefaultItemID: slugItemID("p0", name, kind)}
	case kind == "ps" || name == "银白盒子" || hasStringToken(it.Flags, "s") && kind == "p":
		return ItemBehaviorMeta{BehaviorID: BehaviorPackBox, DefaultItemID: slugItemID("pbox", name, kind)}
	case kind == "p":
		return ItemBehaviorMeta{BehaviorID: BehaviorPackPresent, DefaultItemID: slugItemID("pres", name, kind)}
	case strings.HasPrefix(kind, "ygo"):
		return ItemBehaviorMeta{BehaviorID: BehaviorPackYGO, DefaultItemID: "pack_ygo"}
	case strings.HasPrefix(kind, "fy"):
		return ItemBehaviorMeta{BehaviorID: BehaviorPackFY, DefaultItemID: "pack_fy"}
	case strings.HasPrefix(kind, "ER"):
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilRadar, DefaultItemID: slugItemID("radar", name, kind)}
	case strings.HasPrefix(kind, "EW"):
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilWeather, DefaultItemID: slugItemID("wth", name, kind)}
	case strings.HasPrefix(kind, "B"):
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilBattery, DefaultItemID: slugItemID("bat", name, kind)}
	case kind == "U":
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilMinesweeper, DefaultItemID: slugItemID("sweep", name, kind)}
	case strings.HasPrefix(kind, "TN"):
		return ItemBehaviorMeta{BehaviorID: BehaviorUtilTrapDeploy, DefaultItemID: slugItemID("trap", name, kind)}
	case strings.Contains(name, "磨刀石"):
		return ItemBehaviorMeta{BehaviorID: BehaviorModWhetstone, DefaultItemID: slugItemID("whet", name, kind)}
	case strings.Contains(name, "钉"):
		return ItemBehaviorMeta{BehaviorID: BehaviorModNail, DefaultItemID: slugItemID("nail", name, kind)}
	default:
		return ItemBehaviorMeta{BehaviorID: BehaviorNone, DefaultItemID: slugItemID("misc", name, kind)}
	}
}

func hasStringToken(arr []string, target string) bool {
	for _, s := range arr {
		if s == target {
			return true
		}
	}
	return false
}

// DeriveItemParams extracts structured behavior metadata from legacy Name/Kind/Meta/Flags fields.
func DeriveItemParams(name, kind, meta string, flags []string, behMeta ItemBehaviorMeta) *ItemParams {
	name = strings.TrimSpace(name)
	kind = strings.TrimSpace(kind)
	meta = strings.TrimSpace(meta)

	p := &ItemParams{
		NeedsTarget: behMeta.NeedsTarget,
		TargetKind:  behMeta.TargetKind,
	}
	hasData := p.NeedsTarget || p.TargetKind != ""

	if strings.HasPrefix(kind, "EW") && meta != "" {
		if wid, err := strconv.Atoi(meta); err == nil {
			p.WeatherID = &wid
			hasData = true
		}
	}
	if strings.HasPrefix(kind, "ER") && (meta == "2" || hasStringToken(flags, "2") || strings.Contains(name, "广域")) {
		p.ScanWide = true
		hasData = true
	}
	if strings.HasPrefix(kind, "VS") && strings.HasPrefix(meta, "tl_") {
		p.LearnSkillID = meta
		hasData = true
	}
	if meta == "🍎" {
		p.IsFruit = true
		hasData = true
	}
	if strings.HasPrefix(kind, "ss") {
		songName := strings.Trim(name, "【】")
		switch {
		case strings.Contains(songName, "Alicemagic"):
			p.SongKey = "alicemagic"
		case strings.Contains(songName, "Crow Song"):
			p.SongKey = "crow_song"
		case strings.Contains(songName, "恋歌"):
			p.SongKey = "koika"
		}
		if p.SongKey != "" {
			hasData = true
		}
	}
	if strings.HasPrefix(kind, "PB") && meta != "" && !strings.HasPrefix(meta, "poisoner:") {
		p.PresetPoisonID = meta
		hasData = true
	}
	if strings.HasPrefix(kind, "TO") && meta != "" {
		p.TrapLevel = meta
		hasData = true
	}
	if !hasData && meta != "" && !strings.HasPrefix(meta, "poisoner:") {
		p.LegacyMeta = meta
		hasData = true
	}
	if !hasData {
		return nil
	}
	return p
}
