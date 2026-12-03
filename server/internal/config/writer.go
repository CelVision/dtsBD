package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
)

// WriteJSONFileAtomic serializes v as UTF-8 without BOM indented JSON and atomically replaces path.
func WriteJSONFileAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')

	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}

	if err := os.Rename(tmp, path); err != nil {
		// On Windows, replacing an existing destination occasionally requires removing destination first.
		_ = os.Remove(path)
		if err2 := os.Rename(tmp, path); err2 != nil {
			_ = os.Remove(tmp)
			return err2
		}
	}
	return nil
}

type writableItemSpec struct {
	TemplateID string    `json:"templateId,omitempty"`
	ItemID     string    `json:"itemId,omitempty"`
	Name       *string   `json:"name,omitempty"`
	Kind       *string   `json:"kind,omitempty"`
	Effect     *int      `json:"effect,omitempty"`
	Stack      *int      `json:"stack,omitempty"`
	Flags      *[]string `json:"flags,omitempty"`
	Meta       *string   `json:"meta,omitempty"`
}

func toWritableItemSpec(gd *GameData, it ItemSpec) writableItemSpec {
	if it.TemplateID != "" && gd != nil && gd.TemplatesByID != nil {
		if tmpl := gd.TemplatesByID[it.TemplateID]; tmpl != nil {
			out := writableItemSpec{TemplateID: it.TemplateID}
			if it.Name != "" && it.Name != tmpl.Name {
				n := it.Name
				out.Name = &n
			}
			if it.Kind != "" && it.Kind != tmpl.Kind {
				k := it.Kind
				out.Kind = &k
			}
			if (it.hasEffect || it.Name != "") && it.Effect != tmpl.Effect {
				e := it.Effect
				out.Effect = &e
			}
			if (it.hasStack || it.Name != "") && it.Stack != tmpl.Stack {
				s := it.Stack
				out.Stack = &s
			}
			tFlags := SortedFlagsCopy(tmpl.Flags)
			iFlags := SortedFlagsCopy(it.Flags)
			if (it.hasFlags || len(iFlags) > 0 || len(tFlags) > 0) && !reflect.DeepEqual(iFlags, tFlags) {
				cp := append([]string(nil), it.Flags...)
				out.Flags = &cp
			}
			if it.Meta != tmpl.Meta && it.Meta != "" {
				m := it.Meta
				out.Meta = &m
			}
			return out
		}
		return writableItemSpec{TemplateID: it.TemplateID}
	}
	n := it.Name
	k := it.Kind
	e := it.Effect
	s := it.Stack
	out := writableItemSpec{
		ItemID: it.ItemID,
		Name:   &n,
		Kind:   &k,
		Effect: &e,
		Stack:  &s,
	}
	if len(it.Flags) > 0 {
		fl := append([]string(nil), it.Flags...)
		out.Flags = &fl
	}
	if it.Meta != "" {
		m := it.Meta
		out.Meta = &m
	}
	return out
}

// SaveItemCatalogDomain persists one catalog category file under dataDir/items/{category}.json.
func SaveItemCatalogDomain(dataDir, category string, items []ItemTemplate) error {
	cp := make([]ItemTemplate, len(items))
	for i := range items {
		cp[i] = items[i]
		cp[i].FlagsMask = 0
		if len(items[i].Flags) > 0 {
			cp[i].Flags = append([]string(nil), items[i].Flags...)
		}
		if len(items[i].Tags) > 0 {
			cp[i].Tags = append([]string(nil), items[i].Tags...)
		}
		cp[i].Params = items[i].Params.Clone()
		cp[i].Barrage = items[i].Barrage.Clone()
	}
	sort.Slice(cp, func(i, j int) bool {
		return cp[i].TemplateID < cp[j].TemplateID
	})
	doc := ItemsCatalogFile{
		Version:  "dts2d-catalog-v1",
		Category: category,
		Items:    cp,
	}
	return WriteJSONFileAtomic(filepath.Join(dataDir, "items", category+".json"), doc)
}

type writableMapItemSpawn struct {
	AreaStage int              `json:"areaStage"`
	Count     int              `json:"count"`
	SpawnTier string           `json:"spawnTier"`
	Item      writableItemSpec `json:"item"`
}

type writableMapBranch struct {
	BranchID    int                    `json:"branchId"`
	Name        string                 `json:"name"`
	GridCoord   string                 `json:"gridCoord,omitempty"`
	Description string                 `json:"description,omitempty"`
	BG          string                 `json:"bg,omitempty"`
	Events      []string               `json:"events,omitempty"`
	IsIndoor    bool                   `json:"isIndoor"`
	Flags       []string               `json:"flags,omitempty"`
	Tag         string                 `json:"tag,omitempty"`
	ItemSpawns  []writableMapItemSpawn `json:"itemSpawns,omitempty"`
	NPCSpawns   map[int]int            `json:"npcSpawns,omitempty"`
	Spatial     MapSpatial             `json:"spatial"`
}

type writableMapDef struct {
	ID       int                 `json:"id"`
	Name     string              `json:"name"`
	Tag      string              `json:"tag,omitempty"`
	Branches []writableMapBranch `json:"branches"`
}

// SaveMapDef persists a MapDef JSON file while preserving concise templateId references.
func SaveMapDef(dataDir string, gd *GameData, m *MapDef) error {
	if m == nil {
		return fmt.Errorf("nil MapDef")
	}
	out := writableMapDef{
		ID:       m.ID,
		Name:     m.Name,
		Tag:      m.Tag,
		Branches: make([]writableMapBranch, len(m.Branches)),
	}
	for bi, br := range m.Branches {
		wb := writableMapBranch{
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
		if wb.Spatial.Width <= 0 {
			wb.Spatial.Width = 90
		}
		if wb.Spatial.Height <= 0 {
			wb.Spatial.Height = 90
		}
		if len(br.ItemSpawns) > 0 {
			wb.ItemSpawns = make([]writableMapItemSpawn, len(br.ItemSpawns))
			for si, sp := range br.ItemSpawns {
				wb.ItemSpawns[si] = writableMapItemSpawn{
					AreaStage: sp.AreaStage,
					Count:     sp.Count,
					SpawnTier: sp.SpawnTier,
					Item:      toWritableItemSpec(gd, sp.Item),
				}
			}
		}
		out.Branches[bi] = wb
	}
	return WriteJSONFileAtomic(filepath.Join(dataDir, "maps", fmt.Sprintf("map_%02d.json", m.ID)), out)
}

type writableNpcEquipment struct {
	Weapon    *writableItemSpec `json:"weapon,omitempty"`
	Body      *writableItemSpec `json:"body,omitempty"`
	Head      *writableItemSpec `json:"head,omitempty"`
	Arm       *writableItemSpec `json:"arm,omitempty"`
	Foot      *writableItemSpec `json:"foot,omitempty"`
	Accessory *writableItemSpec `json:"accessory,omitempty"`
}

type writableNpcDef struct {
	ID            int                  `json:"id"`
	TypeID        int                  `json:"typeId"`
	Name          string               `json:"name"`
	Gender        string               `json:"gender,omitempty"`
	Avatar        int                  `json:"avatar"`
	Club          int                  `json:"club"`
	Stats         NpcStats             `json:"stats"`
	Proficiencies NpcProficiencies     `json:"proficiencies"`
	AIProfile     NpcAIProfile         `json:"aiProfile"`
	Equipment     writableNpcEquipment `json:"equipment"`
	Inventory     []writableItemSpec   `json:"inventory,omitempty"`
	Drops         []writableItemSpec   `json:"drops,omitempty"`
	ClubSkills    map[string]any       `json:"clubSkills,omitempty"`
	EvolveTo      string               `json:"evolveTo,omitempty"`
	Probability   float64              `json:"probability,omitempty"`
}

type writableNpcCatalog struct {
	Version   string                    `json:"version"`
	NPCs      []writableNpcDef          `json:"npcs"`
	EvolveMap map[int]map[string]string `json:"evolveMap,omitempty"`
}

// SaveNpcCatalog persists npcs.json while keeping catalog item references compact.
func SaveNpcCatalog(dataDir string, gd *GameData, cat *NpcCatalog) error {
	if cat == nil {
		return fmt.Errorf("nil NpcCatalog")
	}
	ver := cat.Version
	if ver == "" {
		ver = "dts2d-m0"
	}
	out := writableNpcCatalog{
		Version:   ver,
		NPCs:      make([]writableNpcDef, len(cat.NPCs)),
		EvolveMap: cat.EvolveMap,
	}
	compactPtr := func(p *ItemSpec) *writableItemSpec {
		if p == nil || (p.TemplateID == "" && p.Name == "") {
			return nil
		}
		w := toWritableItemSpec(gd, *p)
		return &w
	}
	for i, n := range cat.NPCs {
		wn := writableNpcDef{
			ID:            n.ID,
			TypeID:        n.TypeID,
			Name:          n.Name,
			Gender:        n.Gender,
			Avatar:        n.Avatar,
			Club:          n.Club,
			Stats:         n.Stats,
			Proficiencies: n.Proficiencies,
			AIProfile:     n.AIProfile,
			Equipment: writableNpcEquipment{
				Weapon:    compactPtr(n.Equipment.Weapon),
				Body:      compactPtr(n.Equipment.Body),
				Head:      compactPtr(n.Equipment.Head),
				Arm:       compactPtr(n.Equipment.Arm),
				Foot:      compactPtr(n.Equipment.Foot),
				Accessory: compactPtr(n.Equipment.Accessory),
			},
			ClubSkills:  n.ClubSkills,
			EvolveTo:    n.EvolveTo,
			Probability: n.Probability,
		}
		for _, it := range n.Inventory {
			wn.Inventory = append(wn.Inventory, toWritableItemSpec(gd, it))
		}
		for _, it := range n.Drops {
			wn.Drops = append(wn.Drops, toWritableItemSpec(gd, it))
		}
		out.NPCs[i] = wn
	}
	return WriteJSONFileAtomic(filepath.Join(dataDir, "npcs.json"), out)
}
