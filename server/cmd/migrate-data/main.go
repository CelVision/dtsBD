package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dts2d/internal/config"
)

var (
	brRe   = regexp.MustCompile(`(?i)<br\s*/?>`)
	htmlRe = regexp.MustCompile(`<[^>]+>`)
)

func main() {
	src := flag.String("src", "../legacy/backend/gamedata/config", "legacy PHP/JSON config directory")
	dst := flag.String("dst", "./data", "target normalized Go JSON data directory")
	forceOverwrite := flag.Bool("force-overwrite-catalog", false, "override protection and overwrite catalog-migrated server/data files")
	flag.Parse()

	if !*forceOverwrite {
		if info, err := os.Stat(filepath.Join(*dst, "items")); err == nil && info.IsDir() {
			log.Fatalf("refusing to run legacy migrate-data: %s/items catalog is already the source of truth (use catalog-ctl, or pass -force-overwrite-catalog if intentional)", *dst)
		}
	}

	if err := run(*src, *dst); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Printf("migration completed successfully -> %s", *dst)
}

func run(srcDir, dstDir string) error {
	if err := os.MkdirAll(filepath.Join(dstDir, "maps"), 0o755); err != nil {
		return err
	}

	if err := migrateMaps(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate maps: %w", err)
	}
	if err := migrateNPCs(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate npcs: %w", err)
	}
	if err := migrateSpawnRules(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate spawn_rules: %w", err)
	}
	if err := migrateRecipes(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate recipes: %w", err)
	}
	if err := migrateShops(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate shops: %w", err)
	}
	if err := migrateLootPools(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate loot_pools: %w", err)
	}
	if err := migrateSpecialCraft(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate special_craft: %w", err)
	}
	if err := migrateSetItems(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate setitems: %w", err)
	}
	if err := migrateAudio(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate audio: %w", err)
	}
	if err := migrateCombatMath(srcDir, dstDir); err != nil {
		return fmt.Errorf("migrate combat_math: %w", err)
	}
	if err := writeWeaponActions(dstDir); err != nil {
		return fmt.Errorf("write weapon_actions: %w", err)
	}
	if err := writeClubsBase6(dstDir); err != nil {
		return fmt.Errorf("write clubs_base6: %w", err)
	}
	if err := writeItemsBehavior(dstDir); err != nil {
		return fmt.Errorf("write items_behavior: %w", err)
	}
	return nil
}

// --- Maps ---

type rawMapsIndex struct {
	MapIDs  []int `json:"map_ids"`
	Summary map[string]struct {
		Name     string `json:"name"`
		Branches int    `json:"branches"`
		Tag      string `json:"tag"`
	} `json:"summary"`
}

type rawMapFile struct {
	Mid      int `json:"mid"`
	Branches []struct {
		PlsInfo  string          `json:"plsinfo"`
		XyInfo   string          `json:"xyinfo"`
		AreaInfo string          `json:"areainfo"`
		BG       any             `json:"bg"`
		Events   []string        `json:"events"`
		IsIndoor any             `json:"isindoor"`
		Flags    []string        `json:"flags"`
		Tag      string          `json:"tag"`
		Item     [][]string      `json:"item"`
		NPC      json.RawMessage `json:"npc"`
	} `json:"branches"`
}

func migrateMaps(srcDir, dstDir string) error {
	var rawIdx rawMapsIndex
	if err := readRawJSON(filepath.Join(srcDir, "maps_1", "_index.json"), &rawIdx); err != nil {
		return err
	}

	idx := config.MapIndex{
		Version: "dts2d-m0",
		MapSize: 90.0,
		MapIDs:  rawIdx.MapIDs,
		Summary: make(map[int]config.MapSummaryEntry, len(rawIdx.Summary)),
	}
	for k, v := range rawIdx.Summary {
		mid, _ := strconv.Atoi(k)
		idx.Summary[mid] = config.MapSummaryEntry{
			Name:     v.Name,
			Branches: v.Branches,
			Tag:      v.Tag,
		}
	}
	if err := writeCleanJSON(filepath.Join(dstDir, "maps", "index.json"), idx); err != nil {
		return err
	}

	for _, mid := range rawIdx.MapIDs {
		var rm rawMapFile
		srcFile := filepath.Join(srcDir, "maps_1", fmt.Sprintf("map_%02d.json", mid))
		if err := readRawJSON(srcFile, &rm); err != nil {
			return fmt.Errorf("read %s: %w", srcFile, err)
		}

		sum := idx.Summary[mid]
		m := config.MapDef{
			ID:       mid,
			Name:     sum.Name,
			Tag:      sum.Tag,
			Branches: make([]config.MapBranch, 0, len(rm.Branches)),
		}

		for bi, rb := range rm.Branches {
			npcMap, err := parseBranchNPCs(rb.NPC)
			if err != nil {
				return fmt.Errorf("map %d branch %d npc: %w", mid, bi, err)
			}

			spawns := make([]config.MapItemSpawn, 0, len(rb.Item))
			for ii, tuple := range rb.Item {
				if len(tuple) < 7 {
					return fmt.Errorf("map %d branch %d item %d length %d < 7", mid, bi, ii, len(tuple))
				}
				stage := toInt(tuple[0])
				cnt := toInt(tuple[1])
				it := buildItemSpec(tuple[2], tuple[3], tuple[4], tuple[5], tuple[6])
				tier := "ground"
				if isChestTierKind(it.Kind) {
					tier = "chest"
				}
				spawns = append(spawns, config.MapItemSpawn{
					AreaStage: stage,
					Count:     cnt,
					SpawnTier: tier,
					Item:      it,
				})
			}

			name := rb.PlsInfo
			if name == "" && bi == 0 {
				name = sum.Name
			}
			tag := rb.Tag
			if tag == "" {
				tag = sum.Tag
			}

			spatial := config.MapSpatial{
				Width:  90.0,
				Height: 90.0,
			}
			if mid != 99 {
				spatial.Landmarks = []config.Landmark{
					{Name: name + "中心", Kind: "zone_center", X: 45, Y: 45},
				}
				spatial.ChestPoints = []config.Vec2{
					{X: 22, Y: 22},
					{X: 68, Y: 68},
				}
			}

			m.Branches = append(m.Branches, config.MapBranch{
				BranchID:    bi,
				Name:        name,
				GridCoord:   rb.XyInfo,
				Description: stripHTML(rb.AreaInfo),
				BG:          toStr(rb.BG),
				Events:      rb.Events,
				IsIndoor:    toBool(rb.IsIndoor),
				Flags:       rb.Flags,
				Tag:         tag,
				ItemSpawns:  spawns,
				NPCSpawns:   npcMap,
				Spatial:     spatial,
			})
		}

		dstFile := filepath.Join(dstDir, "maps", fmt.Sprintf("map_%02d.json", mid))
		if err := writeCleanJSON(dstFile, m); err != nil {
			return err
		}
	}
	return nil
}

func parseBranchNPCs(raw json.RawMessage) (map[int]int, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || trimmed == "[]" {
		return nil, nil
	}
	if strings.HasPrefix(trimmed, "[") {
		var ids []int
		if err := json.Unmarshal(raw, &ids); err != nil {
			return nil, err
		}
		out := make(map[int]int, len(ids))
		for _, id := range ids {
			out[id] = 1
		}
		return out, nil
	}
	var strMap map[string]int
	if err := json.Unmarshal(raw, &strMap); err != nil {
		return nil, err
	}
	out := make(map[int]int, len(strMap))
	for k, v := range strMap {
		id, err := strconv.Atoi(k)
		if err != nil {
			return nil, err
		}
		out[id] = v
	}
	return out, nil
}

func isChestTierKind(kind string) bool {
	return strings.HasPrefix(kind, "p0") ||
		strings.HasPrefix(kind, "p1") ||
		strings.HasPrefix(kind, "ps") ||
		strings.HasPrefix(kind, "ygo") ||
		strings.HasPrefix(kind, "fy") ||
		strings.HasPrefix(kind, "🎆") ||
		kind == "ZA"
}

// --- NPCs ---

type rawNpcDictFile struct {
	NpcDict   map[string]map[string]map[string]any `json:"npcdict"`
	NpcEvolve map[string]map[string]string         `json:"npc_evolve"`
}

func migrateNPCs(srcDir, dstDir string) error {
	var raw rawNpcDictFile
	if err := readRawJSON(filepath.Join(srcDir, "npc_dict_1.json"), &raw); err != nil {
		return err
	}

	evolveMap := make(map[int]map[string]string, len(raw.NpcEvolve))
	typeIDs := make([]int, 0, len(raw.NpcDict))
	for tidStr := range raw.NpcDict {
		tid, err := strconv.Atoi(tidStr)
		if err != nil {
			return fmt.Errorf("invalid npc typeId %q: %w", tidStr, err)
		}
		typeIDs = append(typeIDs, tid)
	}
	sort.Ints(typeIDs)

	for tidStr, m := range raw.NpcEvolve {
		tid, err := strconv.Atoi(tidStr)
		if err == nil {
			evolveMap[tid] = m
		}
	}

	var npcs []config.NpcDef
	nextID := 1
	for _, tid := range typeIDs {
		group := raw.NpcDict[strconv.Itoa(tid)]
		names := make([]string, 0, len(group))
		for n := range group {
			names = append(names, n)
		}
		sort.Strings(names)

		for _, nameKey := range names {
			rec := group[nameKey]
			name := toStr(rec["name"])
			if name == "" {
				name = nameKey
			}
			mhp := toInt(rec["mhp"])
			hp := toInt(rec["hp"])
			if hp <= 0 {
				hp = mhp
			}

			var skillsMap map[string]any
			if cs, ok := rec["clubskillpara"].(map[string]any); ok && len(cs) > 0 {
				skillsMap = cs
			}

			evolveTo := ""
			if em, ok := evolveMap[tid]; ok {
				evolveTo = em[name]
			}

			eq := config.NpcEquipment{
				Weapon:    optItemSpec(rec, "wep", ""),
				Body:      optItemSpec(rec, "arb", ""),
				Head:      optItemSpec(rec, "arh", ""),
				Arm:       optItemSpec(rec, "ara", ""),
				Foot:      optItemSpec(rec, "arf", ""),
				Accessory: optItemSpec(rec, "art", ""),
			}

			var inv []config.ItemSpec
			for slot := 1; slot <= 6; slot++ {
				if it := optItemSpec(rec, "itm", strconv.Itoa(slot)); it != nil {
					inv = append(inv, *it)
				}
			}
			var drops []config.ItemSpec
			if it0 := optItemSpec(rec, "itm", "0"); it0 != nil {
				drops = append(drops, *it0)
			}

			npcs = append(npcs, config.NpcDef{
				ID:     nextID,
				TypeID: tid,
				Name:   name,
				Gender: toStr(rec["gd"]),
				Avatar: toInt(rec["icon"]),
				Club:   toInt(rec["club"]),
				Stats: config.NpcStats{
					HP:      hp,
					MaxHP:   mhp,
					MaxSP:   toInt(rec["msp"]),
					Att:     toInt(rec["att"]),
					Def:     toInt(rec["def"]),
					Level:   toInt(rec["lvl"]),
					Skill:   toInt(rec["skill"]),
					Money:   toInt(rec["money"]),
					Rage:    toInt(rec["rage"]),
					RP:      toInt(rec["rp"]),
					Inf:     toStr(rec["inf"]),
					Horizon: toInt(rec["horizon"]),
				},
				Proficiencies: config.NpcProficiencies{
					WP: toInt(rec["wp"]),
					WK: toInt(rec["wk"]),
					WC: toInt(rec["wc"]),
					WG: toInt(rec["wg"]),
					WD: toInt(rec["wd"]),
					WF: toInt(rec["wf"]),
				},
				AIProfile: config.NpcAIProfile{
					Tier:        classifyNpcTier(tid, name),
					Pose:        toInt(rec["pose"]),
					Tactic:      toInt(rec["tactic"]),
					Mode:        toInt(rec["mode"]),
					HelpCount:   toInt(rec["help_count"]),
					Description: stripHTML(toStr(rec["description"])),
				},
				Equipment:   eq,
				Inventory:   inv,
				Drops:       drops,
				ClubSkills:  skillsMap,
				EvolveTo:    evolveTo,
				Probability: toFloat(rec["probability"]),
			})
			nextID++
		}
	}

	cat := config.NpcCatalog{
		Version:   "dts2d-m0",
		NPCs:      npcs,
		EvolveMap: evolveMap,
	}
	return writeCleanJSON(filepath.Join(dstDir, "npcs.json"), cat)
}

func optItemSpec(rec map[string]any, prefix, suffix string) *config.ItemSpec {
	name := strings.TrimSpace(toStr(rec[prefix+suffix]))
	if name == "" {
		return nil
	}
	kind := toStr(rec[prefix+"k"+suffix])
	eff := rec[prefix+"e"+suffix]
	stk := rec[prefix+"s"+suffix]
	sk := rec[prefix+"sk"+suffix]
	it := buildItemSpec(name, kind, eff, stk, sk)
	return &it
}

func classifyNpcTier(tid int, name string) string {
	switch tid {
	case 1, 9, 14, 15:
		return "boss"
	case 90, 91, 92:
		return "minion"
	case 2, 4, 11, 13, 19, 25:
		if strings.Contains(name, "全息") || strings.Contains(name, "幻象") || strings.Contains(name, "托管") {
			return "hologram"
		}
		return "artisan"
	case 5, 6, 7, 12:
		return "artisan"
	default:
		return "special"
	}
}

// --- Spawn Rules ---

type rawSpawnRulesFile struct {
	GameMapsMode *config.GameMapsMode `json:"game_maps_mode"`
	Config       map[string]map[string]struct {
		Num     int      `json:"num"`
		Pls     any      `json:"pls"`
		Exclude []string `json:"exclude"`
	} `json:"npc_spawn_config"`
	SubPls map[string]map[string][]int `json:"npc_sub_pls"`
}

func migrateSpawnRules(srcDir, dstDir string) error {
	var raw rawSpawnRulesFile
	if err := readRawJSON(filepath.Join(srcDir, "spawn_rules_2.json"), &raw); err != nil {
		return err
	}

	var rules []config.NpcSpawnRule
	for _, stage := range []string{"init", "add"} {
		group := raw.Config[stage]
		tids := make([]int, 0, len(group))
		for k := range group {
			tid, _ := strconv.Atoi(k)
			tids = append(tids, tid)
		}
		sort.Ints(tids)
		for _, tid := range tids {
			r := group[strconv.Itoa(tid)]
			rule := config.NpcSpawnRule{
				TypeID:     tid,
				SpawnStage: stage,
				Num:        r.Num,
				Exclude:    r.Exclude,
			}
			switch v := r.Pls.(type) {
			case nil:
				rule.TargetMode = "any"
			case float64:
				mid := int(v)
				if mid == 99 {
					rule.TargetMode = "any"
				} else {
					rule.TargetMode = "map_ids"
					rule.MapIDs = []int{mid}
				}
			case string:
				if strings.HasPrefix(v, "name:") {
					rule.TargetMode = "map_name"
					rule.MapName = strings.TrimPrefix(v, "name:")
				} else {
					rule.TargetMode = "map_name"
					rule.MapName = v
				}
			case []any:
				rule.TargetMode = "map_ids"
				for _, elem := range v {
					rule.MapIDs = append(rule.MapIDs, toInt(elem))
				}
			default:
				rule.TargetMode = "any"
			}
			rules = append(rules, rule)
		}
	}

	subOverrides := make(map[int]map[string][]int, len(raw.SubPls))
	for k, v := range raw.SubPls {
		tid, err := strconv.Atoi(k)
		if err == nil {
			subOverrides[tid] = v
		}
	}

	out := config.SpawnRules{
		Version:         "dts2d-m0",
		GameMapsMode:    raw.GameMapsMode,
		Rules:           rules,
		SubMapOverrides: subOverrides,
	}
	return writeCleanJSON(filepath.Join(dstDir, "spawn_rules.json"), out)
}

// --- Recipes, Shops, Loot Pools, Special Craft, Set Items, Audio ---

type rawItemTuple struct {
	Itm   string `json:"itm"`
	Itmk  string `json:"itmk"`
	Itme  any    `json:"itme"`
	Itms  any    `json:"itms"`
	Itmsk any    `json:"itmsk"`
}

func (r rawItemTuple) toSpec() config.ItemSpec {
	return buildItemSpec(r.Itm, r.Itmk, r.Itme, r.Itms, r.Itmsk)
}

func migrateRecipes(srcDir, dstDir string) error {
	var raw struct {
		Recipes []struct {
			Class  string       `json:"class"`
			Stuff  []string     `json:"stuff"`
			Result rawItemTuple `json:"result"`
			Karma1 any          `json:"karma1"`
			Karma2 any          `json:"karma2"`
		} `json:"recipes"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "mixitem_1.json"), &raw); err != nil {
		return err
	}
	out := config.RecipesCatalog{
		Version: "dts2d-m0",
		Recipes: make([]config.RecipeDef, 0, len(raw.Recipes)),
	}
	for _, r := range raw.Recipes {
		out.Recipes = append(out.Recipes, config.RecipeDef{
			Class:  r.Class,
			Stuff:  r.Stuff,
			Result: r.Result.toSpec(),
			Karma1: r.Karma1,
			Karma2: r.Karma2,
		})
	}
	return writeCleanJSON(filepath.Join(dstDir, "recipes.json"), out)
}

func migrateShops(srcDir, dstDir string) error {
	var raw struct {
		Items []struct {
			Kind  int    `json:"kind"`
			Num   int    `json:"num"`
			Price int    `json:"price"`
			Area  int    `json:"area"`
			Itm   string `json:"itm"`
			Itmk  string `json:"itmk"`
			Itme  any    `json:"itme"`
			Itms  any    `json:"itms"`
			Itmsk any    `json:"itmsk"`
		} `json:"items"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "shop_catalog_1.json"), &raw); err != nil {
		return err
	}

	out := config.ShopCatalog{
		Version: "dts2d-m0",
	}
	seenCats := make(map[int]bool)
	pendingHeader := ""
	for _, it := range raw.Items {
		if it.Kind == 0 {
			pendingHeader = strings.TrimSpace(it.Itm)
			continue
		}
		if pendingHeader != "" && !seenCats[it.Kind] {
			out.Categories = append(out.Categories, config.ShopCategory{
				Kind: it.Kind,
				Name: pendingHeader,
			})
			seenCats[it.Kind] = true
			pendingHeader = ""
		}
		out.Items = append(out.Items, config.ShopItem{
			Kind:  it.Kind,
			Num:   it.Num,
			Price: it.Price,
			Area:  it.Area,
			Item:  buildItemSpec(it.Itm, it.Itmk, it.Itme, it.Itms, it.Itmsk),
		})
	}
	return writeCleanJSON(filepath.Join(dstDir, "shops.json"), out)
}

func migrateLootPools(srcDir, dstDir string) error {
	var raw struct {
		FlatPools   map[string][]rawItemTuple `json:"flat_pools"`
		TieredPools map[string]struct {
			Note  string                    `json:"note"`
			Rolls []any                     `json:"rolls"`
			Tiers map[string][]rawItemTuple `json:"tiers"`
		} `json:"tiered_pools"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "loot_pools_1.json"), &raw); err != nil {
		return err
	}

	out := config.LootPoolsCatalog{
		Version:      "dts2d-m0",
		ActivePhase1: []string{"stitem", "stwep", "randomitem", "randomequip", "random00", "box"},
		FlatPools:    make(map[string][]config.ItemSpec, len(raw.FlatPools)),
		TieredPools:  make(map[string]config.TieredPool, len(raw.TieredPools)),
	}
	for k, arr := range raw.FlatPools {
		specs := make([]config.ItemSpec, 0, len(arr))
		for _, it := range arr {
			specs = append(specs, it.toSpec())
		}
		out.FlatPools[k] = specs
	}
	for k, tp := range raw.TieredPools {
		cleanTiers := make(map[string][]config.ItemSpec, len(tp.Tiers))
		for tk, arr := range tp.Tiers {
			specs := make([]config.ItemSpec, 0, len(arr))
			for _, it := range arr {
				specs = append(specs, it.toSpec())
			}
			cleanTiers[tk] = specs
		}
		out.TieredPools[k] = config.TieredPool{
			Note:  tp.Note,
			Rolls: tp.Rolls,
			Tiers: cleanTiers,
		}
	}
	return writeCleanJSON(filepath.Join(dstDir, "loot_pools.json"), out)
}

func migrateSpecialCraft(srcDir, dstDir string) error {
	var raw struct {
		SynItem []struct {
			Result       rawItemTuple `json:"result"`
			Star         int          `json:"star"`
			ReqTuner     string       `json:"req_tuner"`
			ReqMaterials []string     `json:"req_materials"`
		} `json:"synitem"`
		Overlay []struct {
			Result        rawItemTuple `json:"result"`
			Star          int          `json:"star"`
			MaterialCount int          `json:"material_count"`
		} `json:"overlay"`
		WepChange []struct {
			From  string `json:"from"`
			To    string `json:"to"`
			Itmk  string `json:"itmk"`
			Itme  any    `json:"itme"`
			Itms  any    `json:"itms"`
			Itmsk any    `json:"itmsk"`
		} `json:"wepchange"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "special_craft_1.json"), &raw); err != nil {
		return err
	}
	out := config.SpecialCraftCatalog{
		Version: "dts2d-m0",
	}
	for _, s := range raw.SynItem {
		out.Synchro = append(out.Synchro, config.SynchroRecipe{
			Result:       s.Result.toSpec(),
			Star:         s.Star,
			ReqTuner:     s.ReqTuner,
			ReqMaterials: s.ReqMaterials,
		})
	}
	for _, o := range raw.Overlay {
		out.Overlay = append(out.Overlay, config.OverlayRecipe{
			Result:        o.Result.toSpec(),
			Star:          o.Star,
			MaterialCount: o.MaterialCount,
		})
	}
	for _, w := range raw.WepChange {
		out.WepChange = append(out.WepChange, config.WepChangeRecipe{
			From:   w.From,
			Result: buildItemSpec(w.To, w.Itmk, w.Itme, w.Itms, w.Itmsk),
		})
	}
	return writeCleanJSON(filepath.Join(dstDir, "special_craft.json"), out)
}

func migrateSetItems(srcDir, dstDir string) error {
	var raw struct {
		SetItemsInfo map[string]config.SetInfo           `json:"set_items_info"`
		SetItems     map[string]map[string]string        `json:"set_items"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "setitems_1.json"), &raw); err != nil {
		return err
	}
	out := config.SetItemsCatalog{
		Version: "dts2d-m0",
		Info:    raw.SetItemsInfo,
		Slots:   raw.SetItems,
	}
	return writeCleanJSON(filepath.Join(dstDir, "setitems.json"), out)
}

func migrateAudio(srcDir, dstDir string) error {
	var raw struct {
		DefaultVolume int                 `json:"default_volume"`
		EventBGM      map[string][]string `json:"event_bgm"`
		PlsBGM        map[string][]string `json:"pls_bgm"`
		PAreaBGM      []any               `json:"parea_bgm"`
		RegularBGM    []string            `json:"regular_bgm"`
		BGMBook       map[string][]int    `json:"bgmbook"`
		BGMList       []config.AudioTrack `json:"bgmlist"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "audio_1.json"), &raw); err != nil {
		return err
	}
	out := config.AudioCatalog{
		Version:       "dts2d-m0",
		DefaultVolume: raw.DefaultVolume,
		EventBGM:      raw.EventBGM,
		PlsBGM:        raw.PlsBGM,
		PAreaBGM:      raw.PAreaBGM,
		RegularBGM:    raw.RegularBGM,
		BGMBook:       raw.BGMBook,
		BGMList:       raw.BGMList,
	}
	return writeCleanJSON(filepath.Join(dstDir, "audio.json"), out)
}

func migrateCombatMath(srcDir, dstDir string) error {
	var raw struct {
		CounterObbs           map[string]int     `json:"counter_obbs"`
		RangeInfo             map[string]int     `json:"rangeinfo"`
		HitrateObbs           map[string]int     `json:"hitrate_obbs"`
		HitrateMaxObbs        map[string]int     `json:"hitrate_max_obbs"`
		HitrateR              map[string]float64 `json:"hitrate_r"`
		DmgFluc               map[string]int     `json:"dmg_fluc"`
		SkillDmg              map[string]float64 `json:"skill_dmg"`
		DefKind               map[string]string  `json:"def_kind"`
		WeatherAttackModifier []int              `json:"weather_attack_modifier"`
		WeatherDefendModifier []int              `json:"weather_defend_modifier"`
		WeatherFindR          []int              `json:"weather_find_r"`
		WeatherHideR          []int              `json:"weather_hide_r"`
		WeatherActiveR        []int              `json:"weather_active_r"`
		PoseAttackModifier    []int              `json:"pose_attack_modifier"`
		PoseDefendModifier    []int              `json:"pose_defend_modifier"`
		PoseFindModifier      []int              `json:"pose_find_modifier"`
		PoseHideModifier      []int              `json:"pose_hide_modifier"`
		PoseActiveModifier    []int              `json:"pose_active_modifier"`
		PoseCounterModifier   []int              `json:"pose_counter_modifier"`
		TacticAttackModifier  []int              `json:"tactic_attack_modifier"`
		TacticDefendModifier  []int              `json:"tactic_defend_modifier"`
		TacticHideModifier    []int              `json:"tactic_hide_modifier"`
		PlsAttackModifier     []int              `json:"pls_attack_modifier"`
		PlsDefendModifier     []int              `json:"pls_defend_modifier"`
		PlsFindModifier       []int              `json:"pls_find_modifier"`
		PlsHideModifier       []int              `json:"pls_hide_modifier"`
		ExAttack              []string           `json:"ex_attack"`
		ExDefKind             map[string]string  `json:"ex_def_kind"`
		ExGoodWep             map[string]string  `json:"ex_good_wep"`
		ExDmgDef              map[string]string  `json:"ex_dmg_def"`
		ExBaseDmg             map[string]int     `json:"ex_base_dmg"`
		ExMaxDmg              map[string]int     `json:"ex_max_dmg"`
		ExWepDmg              map[string]int     `json:"ex_wep_dmg"`
		ExSkillDmg            map[string]int     `json:"ex_skill_dmg"`
		ExDmgFluc             map[string]int     `json:"ex_dmg_fluc"`
		ExInf                 map[string]string  `json:"ex_inf"`
		ExInfPunish           map[string]float64 `json:"ex_inf_punish"`
		ExInfR                map[string]int     `json:"ex_inf_r"`
		ExMaxInfR             map[string]int     `json:"ex_max_inf_r"`
		ExSkillInfR           map[string]float64 `json:"ex_skill_inf_r"`
		InfAttP               map[string]float64 `json:"inf_att_p"`
		InfDefP               map[string]float64 `json:"inf_def_p"`
		InfHtrP               map[string]float64 `json:"inf_htr_p"`
		InfActiveP            map[string]float64 `json:"inf_active_p"`
		InfCounterP           map[string]float64 `json:"inf_counter_p"`
	}
	if err := readRawJSON(filepath.Join(srcDir, "combatcfg_1.json"), &raw); err != nil {
		return err
	}

	cm := config.CombatMath{
		Version:               "dts2d-m0",
		CounterObbs:           raw.CounterObbs,
		RangeInfo:             raw.RangeInfo,
		HitrateObbs:           raw.HitrateObbs,
		HitrateMaxObbs:        raw.HitrateMaxObbs,
		HitrateR:              raw.HitrateR,
		DmgFluc:               raw.DmgFluc,
		SkillDmg:              raw.SkillDmg,
		DefKind:               raw.DefKind,
		WeatherAttackModifier: raw.WeatherAttackModifier,
		WeatherDefendModifier: raw.WeatherDefendModifier,
		WeatherFindR:          raw.WeatherFindR,
		WeatherHideR:          raw.WeatherHideR,
		WeatherActiveR:        raw.WeatherActiveR,
		PoseAttackModifier:    raw.PoseAttackModifier,
		PoseDefendModifier:    raw.PoseDefendModifier,
		PoseFindModifier:      raw.PoseFindModifier,
		PoseHideModifier:      raw.PoseHideModifier,
		PoseActiveModifier:    raw.PoseActiveModifier,
		PoseCounterModifier:   raw.PoseCounterModifier,
		TacticAttackModifier:  raw.TacticAttackModifier,
		TacticDefendModifier:  raw.TacticDefendModifier,
		TacticHideModifier:    raw.TacticHideModifier,
		PlsAttackModifier:     raw.PlsAttackModifier,
		PlsDefendModifier:     raw.PlsDefendModifier,
		PlsFindModifier:       raw.PlsFindModifier,
		PlsHideModifier:       raw.PlsHideModifier,
		ExAttack:              raw.ExAttack,
		ExDefKind:             raw.ExDefKind,
		ExGoodWep:             raw.ExGoodWep,
		ExDmgDef:              raw.ExDmgDef,
		ExBaseDmg:             raw.ExBaseDmg,
		ExMaxDmg:              raw.ExMaxDmg,
		ExWepDmg:              raw.ExWepDmg,
		ExSkillDmg:            raw.ExSkillDmg,
		ExDmgFluc:             raw.ExDmgFluc,
		ExInf:                 raw.ExInf,
		ExInfPunish:           raw.ExInfPunish,
		ExInfR:                raw.ExInfR,
		ExMaxInfR:             raw.ExMaxInfR,
		ExSkillInfR:           raw.ExSkillInfR,
		InfAttP:               raw.InfAttP,
		InfDefP:               raw.InfDefP,
		InfHtrP:               raw.InfHtrP,
		InfActiveP:            raw.InfActiveP,
		InfCounterP:           raw.InfCounterP,
		Stances: map[string]config.StanceCfg{
			"loot": {
				ID:            "loot",
				Label:         "探物",
				MoveSpeedMult: 1.0,
				EnemyVisionM:  10.0,
				ItemSenseM:    8.5,
				AttackMult:    0.85,
				DefenseMult:   0.85,
			},
			"combat": {
				ID:            "combat",
				Label:         "战斗",
				MoveSpeedMult: 1.0,
				EnemyVisionM:  12.5,
				ItemSenseM:    4.5,
				AttackMult:    1.15,
				DefenseMult:   1.0,
			},
			"stealth_defend": {
				ID:            "stealth_defend",
				Label:         "偷袭+防御",
				MoveSpeedMult: 0.75,
				EnemyVisionM:  11.0,
				ItemSenseM:    4.0,
				AttackMult:    1.10,
				DefenseMult:   1.25,
			},
			"heal": {
				ID:              "heal",
				Label:           "治疗",
				MoveSpeedMult:   0.55,
				EnemyVisionM:    8.5,
				ItemSenseM:      4.0,
				AttackMult:      0.50,
				DefenseMult:     0.75,
				PassiveRegenSec: 1.0,
			},
		},
	}
	return writeCleanJSON(filepath.Join(dstDir, "combat_math.json"), cm)
}

// --- New 2D Realtime Action / Club / Item Baseline Generators ---

func writeWeaponActions(dstDir string) error {
	cat := config.WeaponActionsCatalog{
		Version: "dts2d-m0",
		Profiles: map[string]config.WeaponActionSpec{
			"WN": {Kind: "WN", Name: "空手/拳脚", Category: "melee", RangeM: 1.4, ArcDeg: 85, WindupSec: 0.14, ActiveSec: 0.08, RecoverySec: 0.22, ComboSteps: 2, ComboWindowSec: 0.4, StaminaCost: 4},
			"WP": {Kind: "WP", Name: "殴系钝器", Category: "melee", RangeM: 2.0, ArcDeg: 105, WindupSec: 0.26, ActiveSec: 0.12, RecoverySec: 0.34, ComboSteps: 2, ComboWindowSec: 0.5, StaminaCost: 10},
			"WK": {Kind: "WK", Name: "斩系锐器", Category: "melee", RangeM: 2.2, ArcDeg: 115, WindupSec: 0.12, ActiveSec: 0.09, RecoverySec: 0.18, ComboSteps: 3, ComboWindowSec: 0.45, StaminaCost: 8},
			"WF": {Kind: "WF", Name: "灵系长条魔法波", Category: "wave", RangeM: 4.5, WidthM: 1.5, WindupSec: 0.16, ActiveSec: 0.12, RecoverySec: 0.34, StaminaCost: 10},
			"WC": {Kind: "WC", Name: "投系抛物投掷物", Category: "lob", RangeM: 11.5, BlastRadiusM: 1.4, WindupSec: 0.12, ActiveSec: 0.06, RecoverySec: 0.30, ProjectileMps: 8.5, HomingDegPerS: 18.0, StaminaCost: 9},
			"WG": {Kind: "WG", Name: "射系枪械", Category: "hitscan", RangeM: 18.0, WindupSec: 0.10, ActiveSec: 0.04, RecoverySec: 0.58, ProjectileMps: 36.0, MagazineSize: 6, ReloadSec: 1.8, StaminaCost: 6},
			"WJ": {Kind: "WJ", Name: "射系重型枪械", Category: "hitscan", RangeM: 21.0, WindupSec: 0.18, ActiveSec: 0.05, RecoverySec: 0.87, ProjectileMps: 42.0, MagazineSize: 4, ReloadSec: 2.2, StaminaCost: 12},
			"WD": {Kind: "WD", Name: "爆系爆炸物", Category: "trap", RangeM: 5.5, WindupSec: 0.22, ActiveSec: 0.05, RecoverySec: 0.30, FuseDelaySec: 2.0, BlastRadiusM: 3.5, StaminaCost: 12},
		},
	}
	return writeCleanJSON(filepath.Join(dstDir, "weapon_actions.json"), cat)
}

func writeClubsBase6(dstDir string) error {
	cat := config.ClubsBase6Catalog{
		Version:          "dts2d-m0",
		BaseMoveSpeedMps: 3.0,
		MapSizeMeters:    90.0,
		UniversalSkills: []config.UniversalSkill{
			{ID: "s_hp", Name: "生命强化", Description: "消耗技能点提高最大生命值 (HP/MHP)", MaxLevel: 5},
			{ID: "s_ad", Name: "攻防强化", Description: "消耗技能点提高基础攻击力与防御力", MaxLevel: 5},
			{ID: "f_heal", Name: "自愈", Description: "消耗技能点快速恢复生命与体力并清除异常伤势", MaxLevel: 3},
		},
		Counters: map[string]string{
			"WK": "WG",
			"WG": "WC",
			"WC": "WF",
			"WF": "WP",
			"WP": "WK",
		},
		Clubs: []config.ClubSpec{
			{
				ID:               2,
				Name:             "见敌必斩",
				PrimaryWeaponKey: "WK",
				CountersTarget:   "WG",
				Mobility: config.ClubMobilitySpec{
					ID:             "wk_dash",
					Name:           "定向冲刺",
					Type:           "dash",
					TalentScalable: true,
					DistanceM:      2.5,
					DurationSec:    0.16,
					CooldownSec:    4.0,
					StaminaCost:    18,
				},
				Passive: config.ClubSkillSpec{
					ID:             "wk_triple_combo",
					Name:           "三段连斩",
					Description:    "第三刀触发强力斩击连段与额外破防判定",
					TalentScalable: true,
					MaxLevel:       5,
				},
				Active: config.ClubSkillSpec{
					ID:             "wk_deflect",
					Name:           "偏折",
					Description:    "主动偏折并反弹射系子弹/投射物",
					TalentScalable: true,
					MaxLevel:       5,
					CooldownSec:    6.0,
					StaminaCost:    20,
				},
			},
			{
				ID:               1,
				Name:             "街头霸王",
				PrimaryWeaponKey: "WP",
				CountersTarget:   "WK",
				Mobility: config.ClubMobilitySpec{
					ID:             "wp_charge",
					Name:           "野蛮冲撞",
					Type:           "charge",
					TalentScalable: true,
					SpeedMps:       4.4,
					AccelSec:       0.3,
					DurationSec:    2.0,
					StaggerSec:     0.2,
					SuperArmor:     true,
					CanEarlyBrake:  true,
					CooldownSec:    7.0,
					StaminaCost:    25,
				},
				Passive: config.ClubSkillSpec{
					ID:             "wp_brawler_guard",
					Name:           "强韧体魄",
					Description:    "平 A 抬手携带霸体并常驻提升近身抗性与防御",
					TalentScalable: true,
					MaxLevel:       5,
				},
				Active: config.ClubSkillSpec{
					ID:             "wp_charged_stun",
					Name:           "蓄力闷棍",
					Description:    "蓄力挥击造成高额击晕硬直，正面压制高频近战",
					TalentScalable: true,
					MaxLevel:       5,
					CooldownSec:    8.0,
					StaminaCost:    22,
				},
			},
			{
				ID:               9,
				Name:             "超能力者",
				PrimaryWeaponKey: "WF",
				CountersTarget:   "WP",
				Mobility: config.ClubMobilitySpec{
					ID:             "wf_phase",
					Name:           "虚化飘飞",
					Type:           "phase_float",
					TalentScalable: true,
					SpeedMps:       3.7,
					WindupSec:      0.35,
					DurationSec:    3.0,
					Invulnerable:   true,
					CooldownSec:    10.0,
					StaminaCost:    30,
				},
				Passive: config.ClubSkillSpec{
					ID:             "wf_true_damage",
					Name:           "灵力贯通",
					Description:    "额外消耗体力使符札/法器附带无视防御真实伤害与减速",
					TalentScalable: true,
					MaxLevel:       5,
				},
				Active: config.ClubSkillSpec{
					ID:             "wf_talismans",
					Name:           "灵符急袭",
					Description:    "释放不同射程组合的灵符压制并附加减速 Debuff",
					TalentScalable: true,
					MaxLevel:       5,
					CooldownSec:    6.0,
					StaminaCost:    18,
				},
			},
			{
				ID:               3,
				Name:             "灌篮高手",
				PrimaryWeaponKey: "WC",
				CountersTarget:   "WF",
				Mobility: config.ClubMobilitySpec{
					ID:                  "wc_sprint",
					Name:                "高速疾跑",
					Type:                "sprint",
					TalentScalable:      true,
					SpeedMps:            4.2,
					AccelSec:            0.5,
					HoldToSustain:       true,
					InterruptedByAction: true,
					InterruptTalentID:   "wc_sprint_unbroken",
					CooldownSec:         1.5,
					StaminaCost:         12,
				},
				Passive: config.ClubSkillSpec{
					ID:             "wc_homing",
					Name:           "智能预判",
					Description:    "投掷物具备落点预判提示与轻微飞行轨迹追踪修正",
					TalentScalable: true,
					MaxLevel:       5,
				},
				Active: config.ClubSkillSpec{
					ID:             "wc_burst_throw",
					Name:           "急停急起连投",
					Description:    "快速抛射多发带弧线追踪的投掷物拉开安全距离",
					TalentScalable: true,
					MaxLevel:       5,
					CooldownSec:    5.5,
					StaminaCost:    16,
				},
			},
			{
				ID:               4,
				Name:             "狙击鹰眼",
				PrimaryWeaponKey: "WG",
				CountersTarget:   "WC",
				Mobility: config.ClubMobilitySpec{
					ID:             "wg_roll",
					Name:           "持枪翻滚",
					Type:           "roll",
					TalentScalable: true,
					DistanceM:      2.2,
					DurationSec:    0.5,
					CooldownSec:    4.5,
					StaminaCost:    18,
				},
				Passive: config.ClubSkillSpec{
					ID:             "wg_eagle_sector",
					Name:           "鹰眼扇形侦察",
					Description:    "瞄准方向的扇形区域额外增加索敌视野距离",
					TalentScalable: true,
					MaxLevel:       5,
				},
				Active: config.ClubSkillSpec{
					ID:             "wg_suppress",
					Name:           "精密压制",
					Description:    "瞬时高初速射击，压制中远距离投掷与施法前摇",
					TalentScalable: true,
					MaxLevel:       5,
					CooldownSec:    6.5,
					StaminaCost:    20,
				},
			},
			{
				ID:               5,
				Name:             "拆弹专家",
				PrimaryWeaponKey: "WD",
				CountersTarget:   "NONE",
				Mobility: config.ClubMobilitySpec{
					ID:             "wd_camouflage",
					Name:           "环境伪装潜行",
					Type:           "stealth_camouflage",
					TalentScalable: true,
					SpeedMps:       0.8,
					DetectRadiusM:  2.5,
					HoldToSustain:  true,
					CooldownSec:    2.0,
					StaminaCost:    8,
				},
				Passive: config.ClubSkillSpec{
					ID:             "wd_multi_mine",
					Name:           "多雷同步部署",
					Description:    "可同时埋设并手动同时起爆多个延迟就绪范围爆炸物",
					TalentScalable: true,
					MaxLevel:       5,
				},
				Active: config.ClubSkillSpec{
					ID:             "wd_smoke_bomb",
					Name:           "烟雾弹",
					Description:    "立刻在脚下或指定落点生成遮蔽视野的烟幕掩护撤退",
					TalentScalable: true,
					MaxLevel:       5,
					CooldownSec:    11.0,
					StaminaCost:    24,
					SmokeRadiusM:   4.5,
					SmokeDurSec:    5.0,
				},
			},
		},
	}
	return writeCleanJSON(filepath.Join(dstDir, "clubs_base6.json"), cat)
}

func writeItemsBehavior(dstDir string) error {
	cat := config.ItemsBehaviorCatalog{
		Version: "dts2d-m0",
		Rules: map[string]config.ItemBehavior{
			"HH": {Key: "HH", KindPrefix: "HH", Name: "生命回复品", ActionMode: "channel_consume", ChannelSec: 1.8, MoveCancels: true, DamageCancels: true, EffectSummary: "读条恢复 HP"},
			"HS": {Key: "HS", KindPrefix: "HS", Name: "体力回复品", ActionMode: "channel_consume", ChannelSec: 1.5, MoveCancels: true, DamageCancels: true, EffectSummary: "读条恢复 SP"},
			"HB": {Key: "HB", KindPrefix: "HB", Name: "生命体力双补给", ActionMode: "channel_consume", ChannelSec: 2.0, MoveCancels: true, DamageCancels: true, EffectSummary: "读条同时恢复 HP 与 SP"},
			"HR": {Key: "HR", KindPrefix: "HR", Name: "全恢复大补给", ActionMode: "channel_consume", ChannelSec: 2.5, MoveCancels: true, DamageCancels: true, EffectSummary: "读条恢复高额 HP/SP"},
			"PB": {Key: "PB", KindPrefix: "PB", Name: "毒物双补给", ActionMode: "channel_consume", ChannelSec: 2.0, MoveCancels: true, DamageCancels: true, EffectSummary: "触发中毒伤害与异常状态"},
			"PH": {Key: "PH", KindPrefix: "PH", Name: "毒物生命药", ActionMode: "channel_consume", ChannelSec: 1.8, MoveCancels: true, DamageCancels: true, EffectSummary: "触发中毒伤害与异常状态"},
			"PS": {Key: "PS", KindPrefix: "PS", Name: "毒物耐力药", ActionMode: "channel_consume", ChannelSec: 1.5, MoveCancels: true, DamageCancels: true, EffectSummary: "触发中毒伤害与异常状态"},
			"TO": {Key: "TO", KindPrefix: "TO", Name: "固定/布设陷阱", ActionMode: "deploy_trap", ChannelSec: 1.0, MoveCancels: true, DamageCancels: true, EffectSummary: "在当前位置埋设触发型陷阱"},
			"TN": {Key: "TN", KindPrefix: "TN", Name: "脉冲防线陷阱", ActionMode: "deploy_trap", ChannelSec: 1.0, MoveCancels: true, DamageCancels: true, EffectSummary: "在当前位置部署脉冲防线"},
			"C":  {Key: "C", KindPrefix: "C", Name: "药剂/异常治疗药", ActionMode: "channel_consume", ChannelSec: 1.5, MoveCancels: true, DamageCancels: true, EffectSummary: "战中快速治愈伤势或异常状态"},
			"M":  {Key: "M", KindPrefix: "M", Name: "属性强化药物", ActionMode: "channel_consume", ChannelSec: 1.5, MoveCancels: true, DamageCancels: true, EffectSummary: "永久提升攻防或生命上限"},
			"BANDAGE": {Key: "BANDAGE", KindPrefix: "U", Name: "绷带/战中包扎", ActionMode: "channel_consume", ChannelSec: 2.2, MoveCancels: true, DamageCancels: true, EffectSummary: "治疗部位致伤，非战中可通过右侧菜单消耗体力包扎"},
			"MOBILE_PC": {Key: "MOBILE_PC", KindPrefix: "EE", Name: "移动PC", ActionMode: "toggle_panel", ChannelSec: 3.0, MoveCancels: true, DamageCancels: true, EffectSummary: "骇入终端触发阶段事件、禁用移动或解除锁定结局"},
			"RADAR": {Key: "RADAR", KindPrefix: "ER", Name: "广域雷达", ActionMode: "scan_pulse", ChannelSec: 0.8, MoveCancels: false, DamageCancels: false, EffectSummary: "在右上角雷达短时标记周围敌方声纹/方位"},
		},
	}
	return writeCleanJSON(filepath.Join(dstDir, "items_behavior.json"), cat)
}

// --- Helpers ---

func buildItemSpec(name, kind string, effAny, stkAny, skAny any) config.ItemSpec {
	stk := -1
	stkStr := strings.TrimSpace(toStr(stkAny))
	if stkStr != "∞" && stkStr != "" {
		stk = toInt(stkAny)
	}
	flags, meta := config.ParseLegacyItmsk(toStr(skAny))
	return config.ItemSpec{
		Name:   strings.TrimSpace(name),
		Kind:   strings.TrimSpace(kind),
		Effect: toInt(effAny),
		Stack:  stk,
		Flags:  flags,
		Meta:   meta,
	}
}

func stripHTML(s string) string {
	if s == "" {
		return ""
	}
	s = brRe.ReplaceAllString(s, "\n")
	s = htmlRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

func toStr(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		if x {
			return "1"
		}
		return "0"
	default:
		return fmt.Sprint(x)
	}
}

func toInt(v any) int {
	switch x := v.(type) {
	case nil:
		return 0
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		x = strings.TrimSpace(x)
		if x == "" {
			return 0
		}
		n, err := strconv.Atoi(x)
		if err != nil {
			f, err2 := strconv.ParseFloat(x, 64)
			if err2 != nil {
				return 0
			}
			return int(f)
		}
		return n
	default:
		return 0
	}
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case nil:
		return 0
	case float64:
		return x
	case int:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	default:
		return 0
	}
}

func toBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case int:
		return x != 0
	case string:
		return x == "1" || strings.EqualFold(x, "true")
	default:
		return false
	}
}

func readRawJSON(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

func writeCleanJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
