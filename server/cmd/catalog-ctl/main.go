package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"dts2d/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	fs := flag.NewFlagSet(sub, flag.ExitOnError)

	switch sub {
	case "extract":
		dataDir := fs.String("data", "./data", "path to server/data directory")
		rewrite := fs.Bool("rewrite", false, "also rewrite data files to use templateId references")
		reportPath := fs.String("report", "", "optional JSON report output path")
		_ = fs.Parse(os.Args[2:])
		if err := cmdExtract(*dataDir, *rewrite, *reportPath); err != nil {
			log.Fatalf("extract failed: %v", err)
		}
	case "verify-parity":
		baseDir := fs.String("baseline", "", "path to pre-migration baseline data directory")
		migDir := fs.String("migrated", "./data", "path to catalog-migrated data directory")
		_ = fs.Parse(os.Args[2:])
		if *baseDir == "" {
			log.Fatal("-baseline is required")
		}
		if err := cmdVerifyParity(*baseDir, *migDir); err != nil {
			log.Fatalf("verify-parity failed: %v", err)
		}
	case "validate":
		dataDir := fs.String("data", "./data", "path to server/data directory")
		strict := fs.Bool("strict", true, "require every static item slot to reference a catalog templateId")
		_ = fs.Parse(os.Args[2:])
		if err := cmdValidate(*dataDir, *strict); err != nil {
			log.Fatalf("validate failed: %v", err)
		}
	case "inspect":
		dataDir := fs.String("data", "./data", "path to server/data directory")
		query := fs.String("q", "", "templateId or substring of item name")
		_ = fs.Parse(os.Args[2:])
		if err := cmdInspect(*dataDir, *query); err != nil {
			log.Fatalf("inspect failed: %v", err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: catalog-ctl <extract|verify-parity|validate|inspect> [flags]")
}

type observedGroup struct {
	key        string
	name       string
	kind       string
	effect     int
	flags      []string
	meta       string
	stacks     map[int]int
	flagOrders map[string][]string
	sources    []string
	extraTags  []string
	originTag  string
}

type extractReport struct {
	TotalRecords          int                       `json:"totalRecords"`
	EngineSyntheticAdded  int                       `json:"engineSyntheticAdded"`
	UniqueTemplates       int                       `json:"uniqueTemplates"`
	CategoryCounts        map[string]int            `json:"categoryCounts"`
	StackOverrideGroups   int                       `json:"stackOverrideGroups"`
	FlagOrderNormalizes   []string                  `json:"flagOrderNormalizes,omitempty"`
	MultiSpecSameNameKind []string                  `json:"multiSpecSameNameKind,omitempty"`
	CrossKindNames        []string                  `json:"crossKindNames,omitempty"`
	MissingRecipeInputs   []string                  `json:"missingRecipeInputs,omitempty"`
	WepChangeMatches      []wepChangeResolutionInfo `json:"wepChangeMatches,omitempty"`
}

type wepChangeResolutionInfo struct {
	Index          int    `json:"index"`
	OriginalFrom   string `json:"originalFrom"`
	ResolvedFromID string `json:"resolvedFromTemplateId"`
	ResultID       string `json:"resultTemplateId"`
}

// syntheticEngineItem defines hardcoded runtime starter/fallback/dynamic items so they enter the central catalog.
type syntheticEngineItem struct {
	spec config.ItemSpec
	tag  string
}

var engineSyntheticItems = []syntheticEngineItem{
	{spec: config.ItemSpec{Name: "空手", Kind: "WN", Effect: 0, Stack: -1}, tag: "origin:dynamic"},
	{spec: config.ItemSpec{Name: "悲叹之种", Kind: "X", Effect: 1, Stack: 1}, tag: "origin:dynamic"},
	{spec: config.ItemSpec{Name: "★残骸★", Kind: "HH", Effect: 0, Stack: 1}, tag: "origin:dynamic"},
	{spec: config.ItemSpec{Name: "乌黑的脸", Kind: "X", Effect: 1, Stack: 1}, tag: "origin:dynamic"},
	{spec: config.ItemSpec{Name: "男生校服", Kind: "DB", Effect: 5, Stack: 15}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "女生校服", Kind: "DB", Effect: 5, Stack: 15}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "练习用木刀", Kind: "WK", Effect: 55, Stack: 15}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "杂炊", Kind: "HH", Effect: 100, Stack: 8}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "面包", Kind: "HH", Effect: 120, Stack: 15}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 140, Stack: 15}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "武器补给包", Kind: "p1W", Effect: 1, Stack: 1}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "防具补给包", Kind: "p1E", Effect: 1, Stack: 3}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "道具补给包", Kind: "p1I", Effect: 1, Stack: 1}, tag: "origin:starter"},
	{spec: config.ItemSpec{Name: "制式长刀", Kind: "WK", Effect: 85, Stack: -1}, tag: "origin:engine_fallback"},
	{spec: config.ItemSpec{Name: "制式长刀", Kind: "WK", Effect: 145, Stack: 40}, tag: "origin:engine_fallback"},
	{spec: config.ItemSpec{Name: "精良长刀", Kind: "WK", Effect: 180, Stack: 35}, tag: "origin:engine_fallback"},
}

func cmdExtract(dataDir string, rewrite bool, reportPath string) error {
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		return fmt.Errorf("load %s: %w", dataDir, err)
	}

	groups := make(map[string]*observedGroup)
	totalRecords := 0

	observe := func(it *config.ItemSpec, src, originTag string) {
		if it == nil || strings.TrimSpace(it.Name) == "" || strings.TrimSpace(it.Kind) == "" {
			return
		}
		totalRecords++
		name := strings.TrimSpace(it.Name)
		kind := strings.TrimSpace(it.Kind)
		meta := strings.TrimSpace(it.Meta)
		sorted := config.SortedFlagsCopy(it.Flags)
		key := config.CanonicalSpecKey(name, kind, it.Effect, sorted, meta)

		g, ok := groups[key]
		if !ok {
			g = &observedGroup{
				key:        key,
				name:       name,
				kind:       kind,
				effect:     it.Effect,
				flags:      sorted,
				meta:       meta,
				stacks:     make(map[int]int),
				flagOrders: make(map[string][]string),
			}
			groups[key] = g
		}
		g.stacks[it.Stack]++
		rawOrderKey := strings.Join(it.Flags, ",")
		if _, exists := g.flagOrders[rawOrderKey]; !exists {
			g.flagOrders[rawOrderKey] = append([]string(nil), it.Flags...)
		}
		if src != "" {
			g.sources = append(g.sources, src)
		}
		if originTag != "" && g.originTag == "" {
			g.originTag = originTag
		}
	}

	for _, m := range gd.Maps {
		for bi := range m.Branches {
			for si := range m.Branches[bi].ItemSpawns {
				observe(&m.Branches[bi].ItemSpawns[si].Item, fmt.Sprintf("map:%02d", m.ID), "")
			}
		}
	}
	for _, n := range gd.NPCs.NPCs {
		for _, eq := range []*config.ItemSpec{n.Equipment.Weapon, n.Equipment.Body, n.Equipment.Head, n.Equipment.Arm, n.Equipment.Foot, n.Equipment.Accessory} {
			observe(eq, fmt.Sprintf("npc:%d:equip", n.ID), "")
		}
		for i := range n.Inventory {
			observe(&n.Inventory[i], fmt.Sprintf("npc:%d:inv", n.ID), "")
		}
		for i := range n.Drops {
			observe(&n.Drops[i], fmt.Sprintf("npc:%d:drop", n.ID), "")
		}
	}
	for i := range gd.Shops.Items {
		observe(&gd.Shops.Items[i].Item, fmt.Sprintf("shop:%d", i), "")
	}
	for k, arr := range gd.LootPools.FlatPools {
		for i := range arr {
			observe(&arr[i], "flatPool:"+k, "")
		}
	}
	for k, tp := range gd.LootPools.TieredPools {
		for tk, arr := range tp.Tiers {
			for i := range arr {
				observe(&arr[i], "tieredPool:"+k+"."+tk, "")
			}
		}
	}
	for i := range gd.Recipes.Recipes {
		observe(&gd.Recipes.Recipes[i].Result, fmt.Sprintf("recipe:%d", i), "")
	}
	for i := range gd.SpecialCraft.Synchro {
		observe(&gd.SpecialCraft.Synchro[i].Result, fmt.Sprintf("synchro:%d", i), "")
	}
	for i := range gd.SpecialCraft.Overlay {
		observe(&gd.SpecialCraft.Overlay[i].Result, fmt.Sprintf("overlay:%d", i), "")
	}
	for i := range gd.SpecialCraft.WepChange {
		observe(&gd.SpecialCraft.WepChange[i].Result, fmt.Sprintf("wepchange:%d", i), "")
	}

	// Register hardcoded runtime starter / dynamic / fallback items if not already matched identically.
	syntheticAdded := 0
	for _, syn := range engineSyntheticItems {
		spec := syn.spec
		key := config.CanonicalSpecKey(spec.Name, spec.Kind, spec.Effect, spec.Flags, spec.Meta)
		if _, exists := groups[key]; !exists {
			syntheticAdded++
		}
		observe(&spec, "engine:"+syn.tag, syn.tag)
		totalRecords-- // don't inflate static data record count for synthetic items
	}

	// Assign deterministic unique TemplateIDs sorted cleanly.
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	rep := extractReport{
		TotalRecords:         totalRecords,
		EngineSyntheticAdded: syntheticAdded,
		UniqueTemplates:      len(keys),
		CategoryCounts:       make(map[string]int),
	}

	byDomain := make(map[string][]config.ItemTemplate)
	keyToTemplate := make(map[string]config.ItemTemplate, len(keys))
	usedIDs := make(map[string]string, len(keys))
	byNameTemplates := make(map[string][]config.ItemTemplate)

	for _, k := range keys {
		g := groups[k]
		if len(g.stacks) > 1 {
			rep.StackOverrideGroups++
		}
		if len(g.flagOrders) > 1 {
			rep.FlagOrderNormalizes = append(rep.FlagOrderNormalizes, fmt.Sprintf("%s (%s eff=%d): %v", g.name, g.kind, g.effect, mapKeysSorted(g.flagOrders)))
		}
		defaultStack := pickModeStack(g.stacks)
		tid := config.GenerateTemplateID(g.name, g.kind, g.effect, g.flags, g.meta)
		if prevKey, dup := usedIDs[tid]; dup {
			return fmt.Errorf("TemplateID hash collision %s between %q and %q", tid, prevKey, k)
		}
		usedIDs[tid] = k

		// Keep raw ordering if unique, otherwise canonical sorted ordering.
		tmplFlags := append([]string(nil), g.flags...)
		if len(g.flagOrders) == 1 {
			for _, rawOrd := range g.flagOrders {
				if len(rawOrd) > 0 {
					tmplFlags = append([]string(nil), rawOrd...)
				}
			}
		}

		var tags []string
		tags = append(tags, "name:"+g.name)
		if g.originTag != "" {
			tags = append(tags, g.originTag)
		}
		if hasStarterContext(g.sources) && g.originTag == "" {
			// Also note setitems tags if present.
		}

		specTmp := config.ItemSpec{
			TemplateID: tid,
			Name:       g.name,
			Kind:       g.kind,
			Effect:     g.effect,
			Stack:      defaultStack,
			Flags:      tmplFlags,
			Meta:       g.meta,
		}
		behMeta := config.ResolveItemBehavior(&specTmp)
		params := config.DeriveItemParams(g.name, g.kind, g.meta, tmplFlags, behMeta)
		if g.originTag == "origin:dynamic" {
			if params == nil {
				params = &config.ItemParams{}
			}
			params.DynamicOnly = true
		} else if g.originTag == "origin:starter" {
			if params == nil {
				params = &config.ItemParams{}
			}
			params.StarterOnly = true
		}

		tmpl := config.ItemTemplate{
			TemplateID: tid,
			Name:       g.name,
			Kind:       g.kind,
			Effect:     g.effect,
			Stack:      defaultStack,
			Flags:      tmplFlags,
			Meta:       g.meta,
			BehaviorID: behMeta.BehaviorID,
			Params:     params,
			Tags:       tags,
		}
		if err := tmpl.Compile(); err != nil {
			return fmt.Errorf("compile generated template %s (%s): %w", tid, g.name, err)
		}

		cat, _ := config.CatalogDomainForKind(g.kind)
		byDomain[cat] = append(byDomain[cat], tmpl)
		rep.CategoryCounts[cat]++
		keyToTemplate[k] = tmpl
		byNameTemplates[tmpl.Name] = append(byNameTemplates[tmpl.Name], tmpl)
	}

	// Diagnostic counts for the extraction report.
	sameNameKindCounts := make(map[string]int)
	kindsByName := make(map[string]map[string]bool)
	for _, k := range keys {
		g := groups[k]
		sameNameKindCounts[g.name+"|"+g.kind]++
		if kindsByName[g.name] == nil {
			kindsByName[g.name] = make(map[string]bool)
		}
		kindsByName[g.name][g.kind] = true
	}
	for nk, cnt := range sameNameKindCounts {
		if cnt > 1 {
			rep.MultiSpecSameNameKind = append(rep.MultiSpecSameNameKind, fmt.Sprintf("%s (%d variants)", nk, cnt))
		}
	}
	sort.Strings(rep.MultiSpecSameNameKind)
	for nm, km := range kindsByName {
		if len(km) > 1 {
			rep.CrossKindNames = append(rep.CrossKindNames, fmt.Sprintf("%s (%v)", nm, mapKeysSorted(km)))
		}
	}
	sort.Strings(rep.CrossKindNames)

	seenMissing := make(map[string]bool)
	for _, rec := range gd.Recipes.Recipes {
		for _, ing := range rec.Stuff {
			clean := strings.TrimSpace(ing)
			if len(byNameTemplates[clean]) == 0 && !seenMissing[clean] {
				seenMissing[clean] = true
				rep.MissingRecipeInputs = append(rep.MissingRecipeInputs, clean)
			}
		}
	}
	sort.Strings(rep.MissingRecipeInputs)

	// Write server/data/items/*.json.
	itemsDir := filepath.Join(dataDir, "items")
	if err := os.MkdirAll(itemsDir, 0o755); err != nil {
		return err
	}
	categories := []string{"weapons", "armor", "accessories", "consumables", "ammo_traps", "special_materials"}
	for _, cat := range categories {
		arr := byDomain[cat]
		sort.Slice(arr, func(i, j int) bool {
			return arr[i].TemplateID < arr[j].TemplateID
		})
		outFile := config.ItemsCatalogFile{
			Version:  "dts2d-catalog-v1",
			Category: cat,
			Items:    arr,
		}
		if err := writePrettyJSON(filepath.Join(itemsDir, cat+".json"), outFile); err != nil {
			return err
		}
	}

	if rewrite {
		wcRes, err := rewriteDataFiles(dataDir, gd, keyToTemplate, byNameTemplates)
		if err != nil {
			return err
		}
		rep.WepChangeMatches = wcRes
	}

	if reportPath != "" {
		if err := os.MkdirAll(filepath.Dir(reportPath), 0o755); err != nil {
			return err
		}
		if err := writePrettyJSON(reportPath, rep); err != nil {
			return err
		}
	}

	fmt.Printf("Extracted %d static records (+%d synthetic) -> %d unique catalog templates in %s\n",
		rep.TotalRecords, rep.EngineSyntheticAdded, rep.UniqueTemplates, itemsDir)
	fmt.Printf("Categories: %v | Stack-override groups: %d | Multi-variant (name,kind): %d | Cross-kind names: %d | Missing recipe inputs: %d\n",
		rep.CategoryCounts, rep.StackOverrideGroups, len(rep.MultiSpecSameNameKind), len(rep.CrossKindNames), len(rep.MissingRecipeInputs))
	if rewrite {
		fmt.Printf("Rewrote data references across maps, npcs, shops, loot_pools, recipes, and special_craft (wepchange=%d)\n", len(rep.WepChangeMatches))
	}
	return nil
}

// itemRefOut serializes concise catalog references without repeating template attributes on disk.
type itemRefOut struct {
	TemplateID string   `json:"templateId"`
	Stack      *int     `json:"stack,omitempty"`
	Flags      []string `json:"flags,omitempty"`
}

func toItemRef(it *config.ItemSpec, keyToTemplate map[string]config.ItemTemplate) (itemRefOut, error) {
	if it == nil || strings.TrimSpace(it.Name) == "" {
		return itemRefOut{}, fmt.Errorf("empty ItemSpec cannot convert to template ref")
	}
	key := config.CanonicalSpecKey(it.Name, it.Kind, it.Effect, it.Flags, it.Meta)
	tmpl, ok := keyToTemplate[key]
	if !ok {
		return itemRefOut{}, fmt.Errorf("no catalog template found for item %q (%s eff=%d)", it.Name, it.Kind, it.Effect)
	}
	ref := itemRefOut{
		TemplateID: tmpl.TemplateID,
	}
	if it.Stack != tmpl.Stack {
		s := it.Stack
		ref.Stack = &s
	}
	return ref, nil
}

func rewriteDataFiles(
	dataDir string,
	gd *config.GameData,
	keyToTemplate map[string]config.ItemTemplate,
	byNameTemplates map[string][]config.ItemTemplate,
) ([]wepChangeResolutionInfo, error) {
	// 1. Maps
	for _, m := range gd.Maps {
		type diskMapSpawn struct {
			AreaStage int        `json:"areaStage"`
			Count     int        `json:"count"`
			SpawnTier string     `json:"spawnTier"`
			Item      itemRefOut `json:"item"`
		}
		type diskBranch struct {
			BranchID    int               `json:"branchId"`
			Name        string            `json:"name"`
			GridCoord   string            `json:"gridCoord,omitempty"`
			Description string            `json:"description,omitempty"`
			BG          string            `json:"bg,omitempty"`
			Events      []string          `json:"events,omitempty"`
			IsIndoor    bool              `json:"isIndoor"`
			Flags       []string          `json:"flags,omitempty"`
			Tag         string            `json:"tag,omitempty"`
			ItemSpawns  []diskMapSpawn    `json:"itemSpawns,omitempty"`
			NPCSpawns   map[int]int       `json:"npcSpawns,omitempty"`
			Spatial     config.MapSpatial `json:"spatial"`
		}
		type diskMapDef struct {
			ID       int          `json:"id"`
			Name     string       `json:"name"`
			Tag      string       `json:"tag,omitempty"`
			Branches []diskBranch `json:"branches"`
		}
		dm := diskMapDef{
			ID:       m.ID,
			Name:     m.Name,
			Tag:      m.Tag,
			Branches: make([]diskBranch, len(m.Branches)),
		}
		for bi, br := range m.Branches {
			dbr := diskBranch{
				BranchID:    br.BranchID,
				Name:        br.Name,
				GridCoord:   br.GridCoord,
				Description: br.Description,
				BG:          br.BG,
				Events:      br.Events,
				IsIndoor:    br.IsIndoor,
				Flags:       br.Flags,
				Tag:         br.Tag,
				NPCSpawns:   br.NPCSpawns,
				Spatial:     br.Spatial,
			}
			for _, sp := range br.ItemSpawns {
				ref, err := toItemRef(&sp.Item, keyToTemplate)
				if err != nil {
					return nil, fmt.Errorf("map %d branch %d: %w", m.ID, bi, err)
				}
				dbr.ItemSpawns = append(dbr.ItemSpawns, diskMapSpawn{
					AreaStage: sp.AreaStage,
					Count:     sp.Count,
					SpawnTier: sp.SpawnTier,
					Item:      ref,
				})
			}
			dm.Branches[bi] = dbr
		}
		outPath := filepath.Join(dataDir, "maps", fmt.Sprintf("map_%02d.json", m.ID))
		if err := writePrettyJSON(outPath, dm); err != nil {
			return nil, err
		}
	}

	// 2. NPCs
	type diskNpcEquip struct {
		Weapon    *itemRefOut `json:"weapon,omitempty"`
		Body      *itemRefOut `json:"body,omitempty"`
		Head      *itemRefOut `json:"head,omitempty"`
		Arm       *itemRefOut `json:"arm,omitempty"`
		Foot      *itemRefOut `json:"foot,omitempty"`
		Accessory *itemRefOut `json:"accessory,omitempty"`
	}
	type diskNpcDef struct {
		ID            int                     `json:"id"`
		TypeID        int                     `json:"typeId"`
		Name          string                  `json:"name"`
		Gender        string                  `json:"gender,omitempty"`
		Avatar        int                     `json:"avatar"`
		Club          int                     `json:"club"`
		Stats         config.NpcStats         `json:"stats"`
		Proficiencies config.NpcProficiencies `json:"proficiencies"`
		AIProfile     config.NpcAIProfile     `json:"aiProfile"`
		Equipment     diskNpcEquip            `json:"equipment"`
		Inventory     []itemRefOut            `json:"inventory,omitempty"`
		Drops         []itemRefOut            `json:"drops,omitempty"`
		ClubSkills    map[string]any          `json:"clubSkills,omitempty"`
		EvolveTo      string                  `json:"evolveTo,omitempty"`
		Probability   float64                 `json:"probability,omitempty"`
	}
	type diskNpcCatalog struct {
		Version   string                    `json:"version"`
		NPCs      []diskNpcDef              `json:"npcs"`
		EvolveMap map[int]map[string]string `json:"evolveMap,omitempty"`
	}
	optRef := func(it *config.ItemSpec) (*itemRefOut, error) {
		if it == nil {
			return nil, nil
		}
		ref, err := toItemRef(it, keyToTemplate)
		if err != nil {
			return nil, err
		}
		return &ref, nil
	}
	dNPCs := diskNpcCatalog{
		Version:   gd.NPCs.Version,
		EvolveMap: gd.NPCs.EvolveMap,
		NPCs:      make([]diskNpcDef, len(gd.NPCs.NPCs)),
	}
	for i, n := range gd.NPCs.NPCs {
		dn := diskNpcDef{
			ID:            n.ID,
			TypeID:        n.TypeID,
			Name:          n.Name,
			Gender:        n.Gender,
			Avatar:        n.Avatar,
			Club:          n.Club,
			Stats:         n.Stats,
			Proficiencies: n.Proficiencies,
			AIProfile:     n.AIProfile,
			ClubSkills:    n.ClubSkills,
			EvolveTo:      n.EvolveTo,
			Probability:   n.Probability,
		}
		var err error
		if dn.Equipment.Weapon, err = optRef(n.Equipment.Weapon); err != nil {
			return nil, err
		}
		if dn.Equipment.Body, err = optRef(n.Equipment.Body); err != nil {
			return nil, err
		}
		if dn.Equipment.Head, err = optRef(n.Equipment.Head); err != nil {
			return nil, err
		}
		if dn.Equipment.Arm, err = optRef(n.Equipment.Arm); err != nil {
			return nil, err
		}
		if dn.Equipment.Foot, err = optRef(n.Equipment.Foot); err != nil {
			return nil, err
		}
		if dn.Equipment.Accessory, err = optRef(n.Equipment.Accessory); err != nil {
			return nil, err
		}
		for idx := range n.Inventory {
			ref, err := toItemRef(&n.Inventory[idx], keyToTemplate)
			if err != nil {
				return nil, err
			}
			dn.Inventory = append(dn.Inventory, ref)
		}
		for idx := range n.Drops {
			ref, err := toItemRef(&n.Drops[idx], keyToTemplate)
			if err != nil {
				return nil, err
			}
			dn.Drops = append(dn.Drops, ref)
		}
		dNPCs.NPCs[i] = dn
	}
	if err := writePrettyJSON(filepath.Join(dataDir, "npcs.json"), dNPCs); err != nil {
		return nil, err
	}

	// 3. Shops
	type diskShopItem struct {
		Kind  int        `json:"kind"`
		Num   int        `json:"num"`
		Price int        `json:"price"`
		Area  int        `json:"area"`
		Item  itemRefOut `json:"item"`
	}
	type diskShopCatalog struct {
		Version    string                `json:"version"`
		Categories []config.ShopCategory `json:"categories"`
		Items      []diskShopItem        `json:"items"`
	}
	dShops := diskShopCatalog{
		Version:    gd.Shops.Version,
		Categories: gd.Shops.Categories,
		Items:      make([]diskShopItem, len(gd.Shops.Items)),
	}
	for i, s := range gd.Shops.Items {
		ref, err := toItemRef(&s.Item, keyToTemplate)
		if err != nil {
			return nil, err
		}
		dShops.Items[i] = diskShopItem{
			Kind:  s.Kind,
			Num:   s.Num,
			Price: s.Price,
			Area:  s.Area,
			Item:  ref,
		}
	}
	if err := writePrettyJSON(filepath.Join(dataDir, "shops.json"), dShops); err != nil {
		return nil, err
	}

	// 4. LootPools
	type diskTieredPool struct {
		Note  string                  `json:"note,omitempty"`
		Rolls []any                   `json:"rolls,omitempty"`
		Tiers map[string][]itemRefOut `json:"tiers"`
	}
	type diskLootPools struct {
		Version      string                    `json:"version"`
		ActivePhase1 []string                  `json:"activePhase1"`
		FlatPools    map[string][]itemRefOut   `json:"flatPools"`
		TieredPools  map[string]diskTieredPool `json:"tieredPools"`
	}
	dPools := diskLootPools{
		Version:      gd.LootPools.Version,
		ActivePhase1: gd.LootPools.ActivePhase1,
		FlatPools:    make(map[string][]itemRefOut, len(gd.LootPools.FlatPools)),
		TieredPools:  make(map[string]diskTieredPool, len(gd.LootPools.TieredPools)),
	}
	for k, arr := range gd.LootPools.FlatPools {
		outArr := make([]itemRefOut, len(arr))
		for i := range arr {
			ref, err := toItemRef(&arr[i], keyToTemplate)
			if err != nil {
				return nil, err
			}
			outArr[i] = ref
		}
		dPools.FlatPools[k] = outArr
	}
	for k, tp := range gd.LootPools.TieredPools {
		dtp := diskTieredPool{
			Note:  tp.Note,
			Rolls: tp.Rolls,
			Tiers: make(map[string][]itemRefOut, len(tp.Tiers)),
		}
		for tk, arr := range tp.Tiers {
			outArr := make([]itemRefOut, len(arr))
			for i := range arr {
				ref, err := toItemRef(&arr[i], keyToTemplate)
				if err != nil {
					return nil, err
				}
				outArr[i] = ref
			}
			dtp.Tiers[tk] = outArr
		}
		dPools.TieredPools[k] = dtp
	}
	if err := writePrettyJSON(filepath.Join(dataDir, "loot_pools.json"), dPools); err != nil {
		return nil, err
	}

	// 5. Recipes
	type diskRecipeDef struct {
		Class  string     `json:"class"`
		Stuff  []string   `json:"stuff"`
		Result itemRefOut `json:"result"`
		Karma1 any        `json:"karma1,omitempty"`
		Karma2 any        `json:"karma2,omitempty"`
	}
	type diskRecipesCatalog struct {
		Version string          `json:"version"`
		Recipes []diskRecipeDef `json:"recipes"`
	}
	dRec := diskRecipesCatalog{
		Version: gd.Recipes.Version,
		Recipes: make([]diskRecipeDef, len(gd.Recipes.Recipes)),
	}
	for i, r := range gd.Recipes.Recipes {
		ref, err := toItemRef(&r.Result, keyToTemplate)
		if err != nil {
			return nil, err
		}
		dRec.Recipes[i] = diskRecipeDef{
			Class:  r.Class,
			Stuff:  r.Stuff,
			Result: ref,
			Karma1: r.Karma1,
			Karma2: r.Karma2,
		}
	}
	if err := writePrettyJSON(filepath.Join(dataDir, "recipes.json"), dRec); err != nil {
		return nil, err
	}

	// 6. SpecialCraft
	type diskSynchro struct {
		Result       itemRefOut `json:"result"`
		Star         int        `json:"star"`
		ReqTuner     string     `json:"reqTuner,omitempty"`
		ReqMaterials []string   `json:"reqMaterials,omitempty"`
	}
	type diskOverlay struct {
		Result        itemRefOut `json:"result"`
		Star          int        `json:"star"`
		MaterialCount int        `json:"materialCount"`
	}
	type diskWepChange struct {
		FromTemplateID string     `json:"fromTemplateId"`
		From           string     `json:"from"`
		Result         itemRefOut `json:"result"`
	}
	type diskSpecialCraft struct {
		Version   string          `json:"version"`
		Synchro   []diskSynchro   `json:"synchro"`
		Overlay   []diskOverlay   `json:"overlay"`
		WepChange []diskWepChange `json:"wepchange"`
	}
	dSC := diskSpecialCraft{
		Version:   gd.SpecialCraft.Version,
		Synchro:   make([]diskSynchro, len(gd.SpecialCraft.Synchro)),
		Overlay:   make([]diskOverlay, len(gd.SpecialCraft.Overlay)),
		WepChange: make([]diskWepChange, len(gd.SpecialCraft.WepChange)),
	}
	for i, s := range gd.SpecialCraft.Synchro {
		ref, err := toItemRef(&s.Result, keyToTemplate)
		if err != nil {
			return nil, err
		}
		dSC.Synchro[i] = diskSynchro{Result: ref, Star: s.Star, ReqTuner: s.ReqTuner, ReqMaterials: s.ReqMaterials}
	}
	for i, o := range gd.SpecialCraft.Overlay {
		ref, err := toItemRef(&o.Result, keyToTemplate)
		if err != nil {
			return nil, err
		}
		dSC.Overlay[i] = diskOverlay{Result: ref, Star: o.Star, MaterialCount: o.MaterialCount}
	}
	var wcRes []wepChangeResolutionInfo
	for i, wc := range gd.SpecialCraft.WepChange {
		resRef, err := toItemRef(&wc.Result, keyToTemplate)
		if err != nil {
			return nil, err
		}
		cleanFrom := strings.TrimSpace(wc.From)
		cands := byNameTemplates[cleanFrom]
		fromTmpl, err := pickWepChangeFromTemplate(cleanFrom, cands)
		if err != nil {
			return nil, fmt.Errorf("wepchange[%d] from=%q: %w", i, wc.From, err)
		}
		dSC.WepChange[i] = diskWepChange{
			FromTemplateID: fromTmpl.TemplateID,
			From:           cleanFrom,
			Result:         resRef,
		}
		wcRes = append(wcRes, wepChangeResolutionInfo{
			Index:          i,
			OriginalFrom:   wc.From,
			ResolvedFromID: fromTmpl.TemplateID,
			ResultID:       resRef.TemplateID,
		})
	}
	if err := writePrettyJSON(filepath.Join(dataDir, "special_craft.json"), dSC); err != nil {
		return nil, err
	}

	return wcRes, nil
}

func pickWepChangeFromTemplate(fromName string, cands []config.ItemTemplate) (config.ItemTemplate, error) {
	if len(cands) == 0 {
		return config.ItemTemplate{}, fmt.Errorf("no template found matching %q", fromName)
	}
	if len(cands) == 1 {
		return cands[0], nil
	}
	// Prefer weapon candidates (Kind starts with "W") carrying the 'j' transformable flag.
	var swappable []config.ItemTemplate
	for _, c := range cands {
		hasJ := false
		for _, f := range c.Flags {
			if f == "j" {
				hasJ = true
				break
			}
		}
		if strings.HasPrefix(c.Kind, "W") && hasJ {
			swappable = append(swappable, c)
		}
	}
	if len(swappable) == 1 {
		return swappable[0], nil
	}
	return config.ItemTemplate{}, fmt.Errorf("ambiguous (%d candidates, %d swappable W+j)", len(cands), len(swappable))
}

func cmdVerifyParity(baseDir, migDir string) error {
	base, err := config.LoadAll(baseDir)
	if err != nil {
		return fmt.Errorf("load baseline %s: %w", baseDir, err)
	}
	mig, err := config.LoadAll(migDir)
	if err != nil {
		return fmt.Errorf("load migrated %s: %w", migDir, err)
	}
	if err := mig.ValidateCatalogStrict(); err != nil {
		return fmt.Errorf("strict catalog validation failed: %w", err)
	}

	var diffs []string
	cmpSpec := func(loc string, a, b *config.ItemSpec) {
		if a == nil && b == nil {
			return
		}
		if a == nil || b == nil {
			diffs = append(diffs, fmt.Sprintf("%s: nil mismatch (%v vs %v)", loc, a == nil, b == nil))
			return
		}
		if strings.TrimSpace(a.Name) != strings.TrimSpace(b.Name) ||
			strings.TrimSpace(a.Kind) != strings.TrimSpace(b.Kind) ||
			a.Effect != b.Effect ||
			a.Stack != b.Stack ||
			strings.TrimSpace(a.Meta) != strings.TrimSpace(b.Meta) ||
			a.FlagsMask != b.FlagsMask ||
			a.BehaviorID != b.BehaviorID {
			diffs = append(diffs, fmt.Sprintf("%s: %+v != %+v", loc, *a, *b))
		}
	}

	if len(base.Maps) != len(mig.Maps) {
		return fmt.Errorf("map count mismatch: %d vs %d", len(base.Maps), len(mig.Maps))
	}
	for mi := range base.Maps {
		bm, mm := base.Maps[mi], mig.Maps[mi]
		if len(bm.Branches) != len(mm.Branches) {
			diffs = append(diffs, fmt.Sprintf("map %d branch count mismatch", bm.ID))
			continue
		}
		for bi := range bm.Branches {
			bbr, mbr := bm.Branches[bi], mm.Branches[bi]
			if len(bbr.ItemSpawns) != len(mbr.ItemSpawns) {
				diffs = append(diffs, fmt.Sprintf("map %d branch %d spawn count mismatch", bm.ID, bi))
				continue
			}
			for ii := range bbr.ItemSpawns {
				cmpSpec(fmt.Sprintf("map:%02d:b%d:sp%d", bm.ID, bi, ii), &bbr.ItemSpawns[ii].Item, &mbr.ItemSpawns[ii].Item)
			}
		}
	}

	if len(base.NPCs.NPCs) != len(mig.NPCs.NPCs) {
		return fmt.Errorf("npc count mismatch: %d vs %d", len(base.NPCs.NPCs), len(mig.NPCs.NPCs))
	}
	for ni := range base.NPCs.NPCs {
		bn, mn := base.NPCs.NPCs[ni], mig.NPCs.NPCs[ni]
		cmpSpec(fmt.Sprintf("npc:%d:wep", bn.ID), bn.Equipment.Weapon, mn.Equipment.Weapon)
		cmpSpec(fmt.Sprintf("npc:%d:body", bn.ID), bn.Equipment.Body, mn.Equipment.Body)
		cmpSpec(fmt.Sprintf("npc:%d:head", bn.ID), bn.Equipment.Head, mn.Equipment.Head)
		cmpSpec(fmt.Sprintf("npc:%d:arm", bn.ID), bn.Equipment.Arm, mn.Equipment.Arm)
		cmpSpec(fmt.Sprintf("npc:%d:foot", bn.ID), bn.Equipment.Foot, mn.Equipment.Foot)
		cmpSpec(fmt.Sprintf("npc:%d:acc", bn.ID), bn.Equipment.Accessory, mn.Equipment.Accessory)
		if len(bn.Inventory) != len(mn.Inventory) {
			diffs = append(diffs, fmt.Sprintf("npc %d inv len mismatch", bn.ID))
		} else {
			for ii := range bn.Inventory {
				cmpSpec(fmt.Sprintf("npc:%d:inv:%d", bn.ID, ii), &bn.Inventory[ii], &mn.Inventory[ii])
			}
		}
		if len(bn.Drops) != len(mn.Drops) {
			diffs = append(diffs, fmt.Sprintf("npc %d drops len mismatch", bn.ID))
		} else {
			for ii := range bn.Drops {
				cmpSpec(fmt.Sprintf("npc:%d:drop:%d", bn.ID, ii), &bn.Drops[ii], &mn.Drops[ii])
			}
		}
	}

	if len(base.Shops.Items) != len(mig.Shops.Items) {
		return fmt.Errorf("shop count mismatch: %d vs %d", len(base.Shops.Items), len(mig.Shops.Items))
	}
	for i := range base.Shops.Items {
		cmpSpec(fmt.Sprintf("shop:%d", i), &base.Shops.Items[i].Item, &mig.Shops.Items[i].Item)
	}

	for k, barr := range base.LootPools.FlatPools {
		marr := mig.LootPools.FlatPools[k]
		if len(barr) != len(marr) {
			diffs = append(diffs, fmt.Sprintf("flatPool %s len mismatch", k))
			continue
		}
		for i := range barr {
			cmpSpec(fmt.Sprintf("flatPool:%s[%d]", k, i), &barr[i], &marr[i])
		}
	}
	for k, btp := range base.LootPools.TieredPools {
		mtp := mig.LootPools.TieredPools[k]
		for tk, barr := range btp.Tiers {
			marr := mtp.Tiers[tk]
			if len(barr) != len(marr) {
				diffs = append(diffs, fmt.Sprintf("tieredPool %s.%s len mismatch", k, tk))
				continue
			}
			for i := range barr {
				cmpSpec(fmt.Sprintf("tieredPool:%s.%s[%d]", k, tk, i), &barr[i], &marr[i])
			}
		}
	}

	if len(base.Recipes.Recipes) != len(mig.Recipes.Recipes) {
		return fmt.Errorf("recipe count mismatch: %d vs %d", len(base.Recipes.Recipes), len(mig.Recipes.Recipes))
	}
	for i := range base.Recipes.Recipes {
		cmpSpec(fmt.Sprintf("recipe:%d", i), &base.Recipes.Recipes[i].Result, &mig.Recipes.Recipes[i].Result)
	}
	for i := range base.SpecialCraft.Synchro {
		cmpSpec(fmt.Sprintf("synchro:%d", i), &base.SpecialCraft.Synchro[i].Result, &mig.SpecialCraft.Synchro[i].Result)
	}
	for i := range base.SpecialCraft.Overlay {
		cmpSpec(fmt.Sprintf("overlay:%d", i), &base.SpecialCraft.Overlay[i].Result, &mig.SpecialCraft.Overlay[i].Result)
	}
	for i := range base.SpecialCraft.WepChange {
		cmpSpec(fmt.Sprintf("wepchange:%d", i), &base.SpecialCraft.WepChange[i].Result, &mig.SpecialCraft.WepChange[i].Result)
	}

	if len(diffs) > 0 {
		limit := len(diffs)
		if limit > 20 {
			limit = 20
		}
		return fmt.Errorf("found %d parity diffs:\n%s", len(diffs), strings.Join(diffs[:limit], "\n"))
	}
	fmt.Printf("PARITY VERIFIED: 0 diffs across all maps (%d), npcs (%d), shops (%d), loot pools, recipes (%d), and special craft! Catalog templates: %d\n",
		len(mig.Maps), len(mig.NPCs.NPCs), len(mig.Shops.Items), len(mig.Recipes.Recipes), len(mig.Templates))
	return nil
}

func cmdValidate(dataDir string, strict bool) error {
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		return err
	}
	if strict {
		if err := gd.ValidateCatalogStrict(); err != nil {
			return err
		}
	}
	b, _ := json.MarshalIndent(gd.Health, "", "  ")
	fmt.Println(string(b))
	return nil
}

func cmdInspect(dataDir, q string) error {
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		return err
	}
	if t, ok := gd.TemplatesByID[q]; ok {
		out := map[string]any{"template": t, "whereUsed": gd.WhereUsed[t.TemplateID]}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	var matches []*config.ItemTemplate
	for _, t := range gd.Templates {
		if q == "" || strings.Contains(strings.ToLower(t.Name), strings.ToLower(q)) || strings.Contains(t.TemplateID, q) {
			matches = append(matches, t)
		}
	}
	if len(matches) > 25 {
		matches = matches[:25]
	}
	b, _ := json.MarshalIndent(matches, "", "  ")
	fmt.Println(string(b))
	return nil
}

func pickModeStack(counts map[int]int) int {
	bestVal := 1
	bestCnt := -1
	for v, c := range counts {
		if c > bestCnt || (c == bestCnt && v < bestVal) {
			bestVal = v
			bestCnt = c
		}
	}
	return bestVal
}

func hasStarterContext(sources []string) bool {
	for _, s := range sources {
		if strings.HasPrefix(s, "engine:") {
			return true
		}
	}
	return false
}

func mapKeysSorted[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func writePrettyJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
