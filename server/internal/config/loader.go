package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// LoadAll reads every cleaned JSON baseline file under dataDir, compiles ItemSpec
// flag bitmasks, builds lookup indexes, and validates core invariants.
func LoadAll(dataDir string) (*GameData, error) {
	gd := &GameData{
		MapsByID:       make(map[int]*MapDef),
		NPCsByID:       make(map[int]*NpcDef),
		ClubsByID:      make(map[int]*ClubSpec),
		ClubSkillsByID: make(map[int]map[string]*ClubTreeSkill),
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
				if err := br.ItemSpawns[ii].Item.Compile(); err != nil {
					return nil, fmt.Errorf("compile item flags map %d item %d: %w", mid, ii, err)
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
		for _, eq := range []*ItemSpec{n.Equipment.Weapon, n.Equipment.Body, n.Equipment.Head, n.Equipment.Arm, n.Equipment.Foot, n.Equipment.Accessory} {
			if eq != nil {
				if err := eq.Compile(); err != nil {
					return nil, fmt.Errorf("compile npc %d equip %q flags: %w", n.ID, eq.Name, err)
				}
			}
		}
		for ii := range n.Inventory {
			if err := n.Inventory[ii].Compile(); err != nil {
				return nil, fmt.Errorf("compile npc %d inv %d flags: %w", n.ID, ii, err)
			}
		}
		for ii := range n.Drops {
			if err := n.Drops[ii].Compile(); err != nil {
				return nil, fmt.Errorf("compile npc %d drop %d flags: %w", n.ID, ii, err)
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
		if err := gd.Recipes.Recipes[i].Result.Compile(); err != nil {
			return nil, fmt.Errorf("compile recipe %d flags: %w", i, err)
		}
	}

	if err := readJSON(filepath.Join(dataDir, "shops.json"), &gd.Shops); err != nil {
		return nil, fmt.Errorf("load shops.json: %w", err)
	}
	for i := range gd.Shops.Items {
		if gd.Shops.Items[i].Kind == 0 {
			return nil, fmt.Errorf("shops.json item %d still has kind=0 category header", i)
		}
		if err := gd.Shops.Items[i].Item.Compile(); err != nil {
			return nil, fmt.Errorf("compile shop item %d flags: %w", i, err)
		}
	}

	if err := readJSON(filepath.Join(dataDir, "loot_pools.json"), &gd.LootPools); err != nil {
		return nil, fmt.Errorf("load loot_pools.json: %w", err)
	}
	for k, arr := range gd.LootPools.FlatPools {
		for i := range arr {
			if err := arr[i].Compile(); err != nil {
				return nil, fmt.Errorf("compile flat pool %s[%d] flags: %w", k, i, err)
			}
		}
	}
	for k, tp := range gd.LootPools.TieredPools {
		for tk, arr := range tp.Tiers {
			for i := range arr {
				if err := arr[i].Compile(); err != nil {
					return nil, fmt.Errorf("compile tiered pool %s.%s[%d] flags: %w", k, tk, i, err)
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "special_craft.json"), &gd.SpecialCraft); err != nil {
		return nil, fmt.Errorf("load special_craft.json: %w", err)
	}
	for i := range gd.SpecialCraft.Synchro {
		if err := gd.SpecialCraft.Synchro[i].Result.Compile(); err != nil {
			return nil, err
		}
	}
	for i := range gd.SpecialCraft.Overlay {
		if err := gd.SpecialCraft.Overlay[i].Result.Compile(); err != nil {
			return nil, err
		}
	}
	for i := range gd.SpecialCraft.WepChange {
		if err := gd.SpecialCraft.WepChange[i].Result.Compile(); err != nil {
			return nil, err
		}
	}

	if err := readJSON(filepath.Join(dataDir, "setitems.json"), &gd.SetItems); err != nil {
		return nil, fmt.Errorf("load setitems.json: %w", err)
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

	return gd, nil
}

func readJSON(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}
