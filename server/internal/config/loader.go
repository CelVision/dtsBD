package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadAll reads every cleaned JSON baseline file under dataDir, loads central item
// catalog templates (when present), resolves catalog references & overrides, compiles
// flag bitmasks, builds lookup indexes, and validates core invariants.
func LoadAll(dataDir string) (*GameData, error) {
	gd := &GameData{
		DataDir:         dataDir,
		TemplatesByID:   make(map[string]*ItemTemplate),
		TemplatesByName: make(map[string][]*ItemTemplate),
		TemplatesByKey:  make(map[string]*ItemTemplate),
		WhereUsed:       make(map[string][]ItemUsageRef),
		Health: CatalogHealthReport{
			CategoryCounts: make(map[string]int),
		},
		MapsByID:       make(map[int]*MapDef),
		NPCsByID:       make(map[int]*NpcDef),
		ClubsByID:      make(map[int]*ClubSpec),
		ClubSkillsByID: make(map[int]map[string]*ClubTreeSkill),
	}

	if err := loadItemCatalog(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load item catalog: %w", err)
	}

	if err := readJSON(filepath.Join(dataDir, "maps", "index.json"), &gd.MapIndex); err != nil {
		return nil, fmt.Errorf("load maps/index.json: %w", err)
	}
	if len(gd.MapIndex.MapIDs) == 0 {
		return nil, fmt.Errorf("maps/index.json has empty mapIds")
	}

	gd.Maps = make([]MapDef, 0, len(gd.MapIndex.MapIDs))
	for _, mid := range gd.MapIndex.MapIDs {
		file := filepath.Join(dataDir, "maps", fmt.Sprintf("map_%02d.json", mid))
		var m MapDef
		if err := readJSON(file, &m); err != nil {
			return nil, fmt.Errorf("load %s: %w", file, err)
		}
		if len(m.Branches) == 0 {
			return nil, fmt.Errorf("map %d has no branches", mid)
		}
		for bi := range m.Branches {
			br := &m.Branches[bi]
			if br.Spatial.Width != 90 || br.Spatial.Height != 90 {
				return nil, fmt.Errorf("map %d branch %d spatial bounds %vx%v != 90x90", mid, bi, br.Spatial.Width, br.Spatial.Height)
			}
			for ii := range br.ItemSpawns {
				detail := fmt.Sprintf("branch=%d spawn=%d stage=%d", bi, ii, br.ItemSpawns[ii].AreaStage)
				if err := gd.ResolveItemSpec(&br.ItemSpawns[ii].Item, fmt.Sprintf("map:%02d", mid), detail); err != nil {
					return nil, fmt.Errorf("resolve map %d branch %d item %d: %w", mid, bi, ii, err)
				}
			}
		}
		gd.Maps = append(gd.Maps, m)
		gd.MapsByID[m.ID] = &gd.Maps[len(gd.Maps)-1]
	}

	if err := readJSON(filepath.Join(dataDir, "npcs.json"), &gd.NPCs); err != nil {
		return nil, fmt.Errorf("load npcs.json: %w", err)
	}
	for i := range gd.NPCs.NPCs {
		n := &gd.NPCs.NPCs[i]
		srcPrefix := fmt.Sprintf("npc:%d", n.ID)
		equipSlots := []struct {
			slot string
			ptr  *ItemSpec
		}{
			{"weapon", n.Equipment.Weapon},
			{"body", n.Equipment.Body},
			{"head", n.Equipment.Head},
			{"arm", n.Equipment.Arm},
			{"foot", n.Equipment.Foot},
			{"accessory", n.Equipment.Accessory},
		}
		for _, eq := range equipSlots {
			if eq.ptr != nil {
				if err := gd.ResolveItemSpec(eq.ptr, srcPrefix+":equip", eq.slot); err != nil {
					return nil, fmt.Errorf("resolve npc %d equip %s: %w", n.ID, eq.slot, err)
				}
			}
		}
		for ii := range n.Inventory {
			if err := gd.ResolveItemSpec(&n.Inventory[ii], srcPrefix+":inv", fmt.Sprintf("slot=%d", ii)); err != nil {
				return nil, fmt.Errorf("resolve npc %d inv %d: %w", n.ID, ii, err)
			}
		}
		for ii := range n.Drops {
			if err := gd.ResolveItemSpec(&n.Drops[ii], srcPrefix+":drop", fmt.Sprintf("idx=%d", ii)); err != nil {
				return nil, fmt.Errorf("resolve npc %d drop %d: %w", n.ID, ii, err)
			}
		}
		gd.NPCsByID[n.ID] = n
	}

	if err := readJSON(filepath.Join(dataDir, "spawn_rules.json"), &gd.SpawnRules); err != nil {
		return nil, fmt.Errorf("load spawn_rules.json: %w", err)
	}
	for i, r := range gd.SpawnRules.Rules {
		switch r.TargetMode {
		case "any", "map_ids", "map_name":
		default:
			return nil, fmt.Errorf("spawn rule %d invalid targetMode %q", i, r.TargetMode)
		}
	}

	if err := readJSON(filepath.Join(dataDir, "recipes.json"), &gd.Recipes); err != nil {
		return nil, fmt.Errorf("load recipes.json: %w", err)
	}
	for i := range gd.Recipes.Recipes {
		rec := &gd.Recipes.Recipes[i]
		if err := gd.ResolveItemSpec(&rec.Result, fmt.Sprintf("recipe:%d", i), "class="+rec.Class); err != nil {
			return nil, fmt.Errorf("resolve recipe %d result: %w", i, err)
		}
		for _, ingName := range rec.Stuff {
			clean := strings.TrimSpace(ingName)
			if tmpls := gd.TemplatesByName[clean]; len(tmpls) > 0 {
				for _, t := range tmpls {
					gd.WhereUsed[t.TemplateID] = append(gd.WhereUsed[t.TemplateID], ItemUsageRef{
						Source: fmt.Sprintf("recipe:%d:stuff", i),
						Detail: rec.Result.Name,
					})
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "shops.json"), &gd.Shops); err != nil {
		return nil, fmt.Errorf("load shops.json: %w", err)
	}
	for i := range gd.Shops.Items {
		if gd.Shops.Items[i].Kind == 0 {
			return nil, fmt.Errorf("shops.json item %d still has kind=0 category header", i)
		}
		detail := fmt.Sprintf("cat=%d area=%d price=%d", gd.Shops.Items[i].Kind, gd.Shops.Items[i].Area, gd.Shops.Items[i].Price)
		if err := gd.ResolveItemSpec(&gd.Shops.Items[i].Item, fmt.Sprintf("shop:%d", i), detail); err != nil {
			return nil, fmt.Errorf("resolve shop item %d: %w", i, err)
		}
	}

	if err := readJSON(filepath.Join(dataDir, "loot_pools.json"), &gd.LootPools); err != nil {
		return nil, fmt.Errorf("load loot_pools.json: %w", err)
	}
	for k, arr := range gd.LootPools.FlatPools {
		for i := range arr {
			if err := gd.ResolveItemSpec(&arr[i], "flatPool:"+k, fmt.Sprintf("idx=%d", i)); err != nil {
				return nil, fmt.Errorf("resolve flat pool %s[%d]: %w", k, i, err)
			}
		}
	}
	for k, tp := range gd.LootPools.TieredPools {
		for tk, arr := range tp.Tiers {
			for i := range arr {
				if err := gd.ResolveItemSpec(&arr[i], "tieredPool:"+k, fmt.Sprintf("tier=%s idx=%d", tk, i)); err != nil {
					return nil, fmt.Errorf("resolve tiered pool %s.%s[%d]: %w", k, tk, i, err)
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "special_craft.json"), &gd.SpecialCraft); err != nil {
		return nil, fmt.Errorf("load special_craft.json: %w", err)
	}
	for i := range gd.SpecialCraft.Synchro {
		if err := gd.ResolveItemSpec(&gd.SpecialCraft.Synchro[i].Result, fmt.Sprintf("synchro:%d", i), "result"); err != nil {
			return nil, err
		}
	}
	for i := range gd.SpecialCraft.Overlay {
		if err := gd.ResolveItemSpec(&gd.SpecialCraft.Overlay[i].Result, fmt.Sprintf("overlay:%d", i), "result"); err != nil {
			return nil, err
		}
	}
	for i := range gd.SpecialCraft.WepChange {
		wc := &gd.SpecialCraft.WepChange[i]
		if wc.FromTemplateID != "" && gd.CatalogLoaded {
			if tmpl, ok := gd.TemplatesByID[wc.FromTemplateID]; !ok || tmpl == nil {
				gd.Health.UnresolvedRefs = append(gd.Health.UnresolvedRefs, fmt.Sprintf("wepchange:%d fromTemplateId=%s", i, wc.FromTemplateID))
				return nil, fmt.Errorf("wepchange %d references unknown fromTemplateId %q", i, wc.FromTemplateID)
			} else {
				if wc.From == "" {
					wc.From = tmpl.Name
				}
				gd.WhereUsed[tmpl.TemplateID] = append(gd.WhereUsed[tmpl.TemplateID], ItemUsageRef{
					Source: fmt.Sprintf("wepchange:%d:from", i),
					Detail: wc.Result.TemplateID,
				})
			}
		}
		if err := gd.ResolveItemSpec(&wc.Result, fmt.Sprintf("wepchange:%d:result", i), wc.From); err != nil {
			return nil, err
		}
		wc.Reversible = wc.Result.FlagsMask&FlagTransformable != 0
	}

	if err := readJSON(filepath.Join(dataDir, "setitems.json"), &gd.SetItems); err != nil {
		return nil, fmt.Errorf("load setitems.json: %w", err)
	}
	if gd.CatalogLoaded {
		for slot, entries := range gd.SetItems.Slots {
			for itemName, setID := range entries {
				for _, tmpl := range gd.TemplatesByName[itemName] {
					gd.WhereUsed[tmpl.TemplateID] = append(gd.WhereUsed[tmpl.TemplateID], ItemUsageRef{
						Source: "setitems:" + slot,
						Detail: setID,
					})
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "audio.json"), &gd.Audio); err != nil {
		return nil, fmt.Errorf("load audio.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "combat_math.json"), &gd.CombatMath); err != nil {
		return nil, fmt.Errorf("load combat_math.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "weapon_actions.json"), &gd.Weapons); err != nil {
		return nil, fmt.Errorf("load weapon_actions.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "clubs_base6.json"), &gd.Clubs); err != nil {
		return nil, fmt.Errorf("load clubs_base6.json: %w", err)
	}
	for i := range gd.Clubs.Clubs {
		c := &gd.Clubs.Clubs[i]
		gd.ClubsByID[c.ID] = c
		skMap := make(map[string]*ClubTreeSkill, len(c.SkillTree))
		for j := range c.SkillTree {
			sk := &c.SkillTree[j]
			skMap[sk.ID] = sk
		}
		gd.ClubSkillsByID[c.ID] = skMap
	}
	for _, requiredID := range []int{1, 2, 3, 4, 5, 9} {
		if _, ok := gd.ClubsByID[requiredID]; !ok {
			return nil, fmt.Errorf("clubs_base6.json missing canonical base club %d", requiredID)
		}
	}
	if err := readJSON(filepath.Join(dataDir, "items_behavior.json"), &gd.Items); err != nil {
		return nil, fmt.Errorf("load items_behavior.json: %w", err)
	}

	computeCatalogHealth(gd)
	return gd, nil
}

func loadItemCatalog(dataDir string, gd *GameData) error {
	itemsDir := filepath.Join(dataDir, "items")
	entries, err := os.ReadDir(itemsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var jsonFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			jsonFiles = append(jsonFiles, e.Name())
		}
	}
	sort.Strings(jsonFiles)
	if len(jsonFiles) == 0 {
		return nil
	}

	gd.CatalogLoaded = true
	for _, fname := range jsonFiles {
		var catFile ItemsCatalogFile
		fullPath := filepath.Join(itemsDir, fname)
		if err := readJSON(fullPath, &catFile); err != nil {
			return fmt.Errorf("load %s: %w", fname, err)
		}
		catLabel := catFile.Category
		if catLabel == "" {
			catLabel = strings.TrimSuffix(fname, ".json")
		}
		for i := range catFile.Items {
			tmpl := catFile.Items[i]
			if err := tmpl.Compile(); err != nil {
				return fmt.Errorf("compile template %s[%d] (%s): %w", fname, i, tmpl.TemplateID, err)
			}
			if _, exists := gd.TemplatesByID[tmpl.TemplateID]; exists {
				return fmt.Errorf("duplicate templateId %q in %s", tmpl.TemplateID, fname)
			}
			stored := tmpl
			gd.Templates = append(gd.Templates, &stored)
			ptr := gd.Templates[len(gd.Templates)-1]
			gd.TemplatesByID[ptr.TemplateID] = ptr
			gd.TemplatesByName[ptr.Name] = append(gd.TemplatesByName[ptr.Name], ptr)
			key := CanonicalSpecKey(ptr.Name, ptr.Kind, ptr.Effect, ptr.Flags, ptr.Meta)
			if _, exists := gd.TemplatesByKey[key]; !exists {
				gd.TemplatesByKey[key] = ptr
			}
			gd.Health.CategoryCounts[catLabel]++
		}
	}
	gd.Health.TemplateCount = len(gd.Templates)
	return nil
}

func computeCatalogHealth(gd *GameData) {
	if !gd.CatalogLoaded {
		return
	}
	for _, tmpl := range gd.Templates {
		refs := gd.WhereUsed[tmpl.TemplateID]
		isDynamicOrStarter := hasStringToken(tmpl.Tags, "origin:dynamic") ||
			hasStringToken(tmpl.Tags, "origin:starter") ||
			hasStringToken(tmpl.Tags, "origin:engine_fallback") ||
			(tmpl.Params != nil && (tmpl.Params.DynamicOnly || tmpl.Params.StarterOnly))
		if tmpl.Deprecated {
			gd.Health.DeprecatedTemplates = append(gd.Health.DeprecatedTemplates, tmpl.TemplateID)
			for _, ref := range refs {
				if !strings.HasPrefix(ref.Source, "recipe:") && !strings.HasPrefix(ref.Source, "setitems:") {
					gd.Health.DeprecatedStillUsed = append(gd.Health.DeprecatedStillUsed,
						fmt.Sprintf("%s -> %s (%s)", tmpl.TemplateID, ref.Source, ref.Detail))
				}
			}
		}
		if len(refs) == 0 && !isDynamicOrStarter && !tmpl.Deprecated {
			gd.Health.UnusedTemplates = append(gd.Health.UnusedTemplates, tmpl.TemplateID)
		}
	}
	seenMissingIng := make(map[string]bool)
	for _, rec := range gd.Recipes.Recipes {
		for _, ing := range rec.Stuff {
			clean := strings.TrimSpace(ing)
			if len(gd.TemplatesByName[clean]) == 0 && !seenMissingIng[clean] {
				seenMissingIng[clean] = true
				gd.Health.UnresolvedIngredients = append(gd.Health.UnresolvedIngredients, clean)
			}
		}
	}
	sort.Strings(gd.Health.UnresolvedIngredients)
	sort.Strings(gd.Health.UnusedTemplates)
	sort.Strings(gd.Health.DeprecatedTemplates)
	sort.Strings(gd.Health.DeprecatedStillUsed)
}

// ValidateCatalogStrict verifies that a catalog-migrated data directory has zero inline
// un-templated static items and zero broken foreign-key references.
func (gd *GameData) ValidateCatalogStrict() error {
	if !gd.CatalogLoaded || len(gd.Templates) == 0 {
		return fmt.Errorf("item catalog is not loaded")
	}
	if len(gd.Health.UnresolvedRefs) > 0 {
		return fmt.Errorf("unresolved catalog references: %v", gd.Health.UnresolvedRefs[:minIntCfg(5, len(gd.Health.UnresolvedRefs))])
	}
	if len(gd.Health.DeprecatedStillUsed) > 0 {
		return fmt.Errorf("deprecated templates still actively referenced: %v", gd.Health.DeprecatedStillUsed[:minIntCfg(5, len(gd.Health.DeprecatedStillUsed))])
	}
	check := func(loc string, it *ItemSpec) error {
		if it == nil || strings.TrimSpace(it.Name) == "" {
			return nil
		}
		if it.TemplateID == "" {
			return fmt.Errorf("%s item %q (%s) is missing templateId", loc, it.Name, it.Kind)
		}
		return nil
	}
	for _, m := range gd.Maps {
		for bi, br := range m.Branches {
			for ii := range br.ItemSpawns {
				if err := check(fmt.Sprintf("map %d branch %d spawn %d", m.ID, bi, ii), &br.ItemSpawns[ii].Item); err != nil {
					return err
				}
			}
		}
	}
	for _, n := range gd.NPCs.NPCs {
		for _, eq := range []*ItemSpec{n.Equipment.Weapon, n.Equipment.Body, n.Equipment.Head, n.Equipment.Arm, n.Equipment.Foot, n.Equipment.Accessory} {
			if err := check(fmt.Sprintf("npc %d equip", n.ID), eq); err != nil {
				return err
			}
		}
		for ii := range n.Inventory {
			if err := check(fmt.Sprintf("npc %d inv %d", n.ID, ii), &n.Inventory[ii]); err != nil {
				return err
			}
		}
		for ii := range n.Drops {
			if err := check(fmt.Sprintf("npc %d drop %d", n.ID, ii), &n.Drops[ii]); err != nil {
				return err
			}
		}
	}
	for i := range gd.Recipes.Recipes {
		if err := check(fmt.Sprintf("recipe %d", i), &gd.Recipes.Recipes[i].Result); err != nil {
			return err
		}
	}
	for i := range gd.Shops.Items {
		if err := check(fmt.Sprintf("shop %d", i), &gd.Shops.Items[i].Item); err != nil {
			return err
		}
	}
	for k, arr := range gd.LootPools.FlatPools {
		for i := range arr {
			if err := check(fmt.Sprintf("flatPool %s[%d]", k, i), &arr[i]); err != nil {
				return err
			}
		}
	}
	for k, tp := range gd.LootPools.TieredPools {
		for tk, arr := range tp.Tiers {
			for i := range arr {
				if err := check(fmt.Sprintf("tieredPool %s.%s[%d]", k, tk, i), &arr[i]); err != nil {
					return err
				}
			}
		}
	}
	for i := range gd.SpecialCraft.Synchro {
		if err := check(fmt.Sprintf("synchro %d", i), &gd.SpecialCraft.Synchro[i].Result); err != nil {
			return err
		}
	}
	for i := range gd.SpecialCraft.Overlay {
		if err := check(fmt.Sprintf("overlay %d", i), &gd.SpecialCraft.Overlay[i].Result); err != nil {
			return err
		}
	}
	for i := range gd.SpecialCraft.WepChange {
		wc := &gd.SpecialCraft.WepChange[i]
		if wc.FromTemplateID == "" {
			return fmt.Errorf("wepchange %d (%q) missing fromTemplateId", i, wc.From)
		}
		if err := check(fmt.Sprintf("wepchange %d", i), &wc.Result); err != nil {
			return err
		}
	}
	return nil
}

func minIntCfg(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func readJSON(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}
