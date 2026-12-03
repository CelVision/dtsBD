package lobby

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/engine"
)

func (s *Server) commitDevDataChange(backupPaths []string, saveFn func(*config.GameData) error) (*config.GameData, error) {
	gd := s.currentGameData()
	if gd == nil || gd.DataDir == "" {
		return nil, fmt.Errorf("服务端未配置 DataDir 路径")
	}

	type fileBackup struct {
		path  string
		existed bool
		data  []byte
	}
	backups := make([]fileBackup, 0, len(backupPaths))
	for _, p := range backupPaths {
		raw, err := os.ReadFile(p)
		if err == nil {
			backups = append(backups, fileBackup{path: p, existed: true, data: raw})
		} else {
			backups = append(backups, fileBackup{path: p, existed: false})
		}
	}
	rollback := func() {
		for _, bk := range backups {
			if bk.existed {
				_ = os.WriteFile(bk.path, bk.data, 0o644)
			} else {
				_ = os.Remove(bk.path)
			}
		}
	}

	if err := saveFn(gd); err != nil {
		rollback()
		return nil, err
	}

	next, err := config.LoadAll(gd.DataDir)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("重载校验失败（已自动回滚）: %w", err)
	}
	if err := next.ValidateCatalogStrict(); err != nil {
		rollback()
		return nil, fmt.Errorf("严格图鉴完整性校验未通过（已自动回滚）: %w", err)
	}
	s.swapGameData(next)
	if s.Rooms != nil {
		s.Rooms.SetGameData(next)
	}
	return next, nil
}

type devMapSummary struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Tag              string `json:"tag,omitempty"`
	Biome            string `json:"biome"`
	BranchesCount    int    `json:"branchesCount"`
	ObstacleCount    int    `json:"obstacleCount"`
	BushCount        int    `json:"bushCount"`
	SceneryCount     int    `json:"sceneryCount"`
	ChestPointCount  int    `json:"chestPointCount"`
	ItemSpawnCount   int    `json:"itemSpawnCount"`
	NpcSpawnCount    int    `json:"npcSpawnCount"`
	HasCustomSpatial bool   `json:"hasCustomSpatial"`
}

type devResolvedSpawn struct {
	AreaStage    int             `json:"areaStage"`
	Count        int             `json:"count"`
	SpawnTier    string          `json:"spawnTier"`
	Item         config.ItemSpec `json:"item"`
	ComputedTier string          `json:"computedTier"`
}

func computeEffectiveMapSpatial(m *config.MapDef, branchIdx int) (effective config.MapSpatial, preset config.MapSpatial, custom bool) {
	br := m.Branches[branchIdx]
	tag := br.Tag
	if tag == "" {
		tag = m.Tag
	}
	meta := engine.ActiveMapMeta{
		ID:        m.ID,
		Name:      br.Name,
		Tag:       tag,
		BranchIdx: branchIdx,
	}
	preset = engine.BuildDefaultMapSpatial(meta)
	saved := br.Spatial
	custom = len(saved.Obstacles) > 0 || len(saved.Bushes) > 0 || len(saved.Scenery) > 0
	if custom {
		effective = saved
		if len(effective.ChestPoints) == 0 {
			effective.ChestPoints = preset.ChestPoints
		}
	} else {
		effective = preset
		if len(saved.ChestPoints) > 0 {
			effective.ChestPoints = saved.ChestPoints
		}
	}
	if effective.Width <= 0 {
		effective.Width = 90
	}
	if effective.Height <= 0 {
		effective.Height = 90
	}
	return effective, preset, custom
}

func computeEffectiveSpawnTier(sp config.MapItemSpawn) string {
	if strings.HasPrefix(sp.Item.Kind, "TO") {
		return "trap"
	}
	switch sp.SpawnTier {
	case "large_chest", "chest":
		return "large_chest"
	case "small_chest":
		return "small_chest"
	case "ground_forced":
		return "ground_forced"
	default:
		if strings.HasPrefix(sp.Item.Kind, "W") || strings.HasPrefix(sp.Item.Kind, "D") {
			if sp.Count <= 2 || sp.Item.Effect >= 120 {
				return "large_chest"
			}
		}
		return "small_chest"
	}
}

func resolveSpawnsView(gd *config.GameData, spawns []config.MapItemSpawn) []devResolvedSpawn {
	out := make([]devResolvedSpawn, 0, len(spawns))
	for _, sp := range spawns {
		it := sp.Item.Clone()
		_ = gd.ResolveItemSpec(&it, "", "")
		out = append(out, devResolvedSpawn{
			AreaStage:    sp.AreaStage,
			Count:        sp.Count,
			SpawnTier:    sp.SpawnTier,
			Item:         it,
			ComputedTier: computeEffectiveSpawnTier(config.MapItemSpawn{AreaStage: sp.AreaStage, Count: sp.Count, SpawnTier: sp.SpawnTier, Item: it}),
		})
	}
	return out
}

func (s *Server) handleDevMaps(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	gd := s.currentGameData()
	summaries := make([]devMapSummary, 0, len(gd.Maps))
	for i := range gd.Maps {
		m := &gd.Maps[i]
		eff, _, custom := computeEffectiveMapSpatial(m, 0)
		br := m.Branches[0]
		summaries = append(summaries, devMapSummary{
			ID:               m.ID,
			Name:             m.Name,
			Tag:              m.Tag,
			Biome:            engine.BiomeForMapID(m.ID),
			BranchesCount:    len(m.Branches),
			ObstacleCount:    len(eff.Obstacles),
			BushCount:        len(eff.Bushes),
			SceneryCount:     len(eff.Scenery),
			ChestPointCount:  len(eff.ChestPoints),
			ItemSpawnCount:   len(br.ItemSpawns),
			NpcSpawnCount:    len(br.NPCSpawns),
			HasCustomSpatial: custom,
		})
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].ID < summaries[j].ID })
	writeJSON(w, http.StatusOK, map[string]any{"maps": summaries})
}

type devLootRebalanceStats struct {
	Entries             int     `json:"entries"`
	TotalCount          int     `json:"totalCount"`
	LargeChestEntries   int     `json:"largeChestEntries"`
	LargeChestCount     int     `json:"largeChestCount"`
	SmallChestEntries   int     `json:"smallChestEntries"`
	SmallChestCount     int     `json:"smallChestCount"`
	GroundForcedEntries int     `json:"groundForcedEntries"`
	GroundForcedCount   int     `json:"groundForcedCount"`
	AvgEffect           float64 `json:"avgEffect"`
}

func summarizeSpawnsStats(gd *config.GameData, spawns []config.MapItemSpawn) devLootRebalanceStats {
	var st devLootRebalanceStats
	var effSum float64
	var effDenom int
	for _, sp := range spawns {
		if sp.Count <= 0 || strings.HasPrefix(sp.Item.Kind, "TO") {
			continue
		}
		it := sp.Item.Clone()
		_ = gd.ResolveItemSpec(&it, "", "")
		tier := computeEffectiveSpawnTier(config.MapItemSpawn{AreaStage: sp.AreaStage, Count: sp.Count, SpawnTier: sp.SpawnTier, Item: it})
		st.Entries++
		st.TotalCount += sp.Count
		effSum += float64(it.Effect * sp.Count)
		effDenom += sp.Count
		switch tier {
		case "large_chest":
			st.LargeChestEntries++
			st.LargeChestCount += sp.Count
		case "ground_forced":
			st.GroundForcedEntries++
			st.GroundForcedCount += sp.Count
		default:
			st.SmallChestEntries++
			st.SmallChestCount += sp.Count
		}
	}
	if effDenom > 0 {
		st.AvgEffect = math.Round((effSum/float64(effDenom))*10) / 10
	}
	return st
}

func clampCoord(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return math.Round(v*100) / 100
}

func cloneMapDef(src *config.MapDef) *config.MapDef {
	raw, _ := json.Marshal(src)
	var cp config.MapDef
	_ = json.Unmarshal(raw, &cp)
	return &cp
}

func (s *Server) handleDevMapDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/dev/maps/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少地图 ID"})
		return
	}
	mapID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效地图 ID"})
		return
	}

	gd := s.currentGameData()
	mDef := gd.MapsByID[mapID]
	if mDef == nil || len(mDef.Branches) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "地图不存在"})
		return
	}

	branchIdx := 0
	if bStr := r.URL.Query().Get("branch"); bStr != "" {
		if b, err := strconv.Atoi(bStr); err == nil && b >= 0 && b < len(mDef.Branches) {
			branchIdx = b
		}
	}

	// GET /api/dev/maps/{id}?branch=0
	if len(parts) == 1 && r.Method == http.MethodGet {
		eff, preset, custom := computeEffectiveMapSpatial(mDef, branchIdx)
		writeJSON(w, http.StatusOK, map[string]any{
			"map":              mDef,
			"branchIdx":        branchIdx,
			"biome":            engine.BiomeForMapID(mDef.ID),
			"hasCustomSpatial": custom,
			"effectiveSpatial": eff,
			"defaultSpatial":   preset,
			"resolvedSpawns":   resolveSpawnsView(gd, mDef.Branches[branchIdx].ItemSpawns),
		})
		return
	}

	action := ""
	if len(parts) >= 2 {
		action = strings.Join(parts[1:], "/")
	}

	switch action {
	case "spatial":
		if r.Method != http.MethodPut {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			BranchIdx int               `json:"branchIdx"`
			Spatial   config.MapSpatial `json:"spatial"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}

		s.devMu.Lock()
		defer s.devMu.Unlock()
		gd = s.currentGameData()
		mDef = gd.MapsByID[mapID]
		if mDef == nil || req.BranchIdx < 0 || req.BranchIdx >= len(mDef.Branches) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效地图或分支索引"})
			return
		}
		sp := req.Spatial
		sp.Width = 90
		sp.Height = 90
		for i := range sp.Obstacles {
			o := &sp.Obstacles[i]
			if strings.TrimSpace(o.ID) == "" {
				o.ID = fmt.Sprintf("m%d_obs_%d", mapID, i+1)
			}
			if o.Kind == "" {
				o.Kind = "cover"
			}
			o.X = clampCoord(o.X, 0, 89)
			o.Y = clampCoord(o.Y, 0, 89)
			o.W = clampCoord(o.W, 0.5, 90-o.X)
			o.H = clampCoord(o.H, 0.5, 90-o.Y)
		}
		for i := range sp.Bushes {
			b := &sp.Bushes[i]
			if strings.TrimSpace(b.ID) == "" {
				b.ID = fmt.Sprintf("m%d_bush_%d", mapID, i+1)
			}
			b.Kind = "bush"
			b.X = clampCoord(b.X, 0, 89)
			b.Y = clampCoord(b.Y, 0, 89)
			b.W = clampCoord(b.W, 0.5, 90-b.X)
			b.H = clampCoord(b.H, 0.5, 90-b.Y)
		}
		for i := range sp.Scenery {
			sc := &sp.Scenery[i]
			if strings.TrimSpace(sc.ID) == "" {
				sc.ID = fmt.Sprintf("m%d_sc_%d", mapID, i+1)
			}
			if sc.Kind == "" {
				sc.Kind = "plaza"
			}
			sc.X = clampCoord(sc.X, 0, 89)
			sc.Y = clampCoord(sc.Y, 0, 89)
			sc.W = clampCoord(sc.W, 0.5, 90-sc.X)
			sc.H = clampCoord(sc.H, 0.5, 90-sc.Y)
		}
		for i := range sp.ChestPoints {
			sp.ChestPoints[i].X = clampCoord(sp.ChestPoints[i].X, 1.5, 88.5)
			sp.ChestPoints[i].Y = clampCoord(sp.ChestPoints[i].Y, 1.5, 88.5)
		}

		cpMap := cloneMapDef(mDef)
		cpMap.Branches[req.BranchIdx].Spatial = sp
		mapPath := filepath.Join(gd.DataDir, "maps", fmt.Sprintf("map_%02d.json", mapID))
		nextGD, err := s.commitDevDataChange([]string{mapPath}, func(cur *config.GameData) error {
			return config.SaveMapDef(cur.DataDir, cur, cpMap)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		eff, _, custom := computeEffectiveMapSpatial(nextGD.MapsByID[mapID], req.BranchIdx)
		writeJSON(w, http.StatusOK, map[string]any{
			"saved":            true,
			"hasCustomSpatial": custom,
			"effectiveSpatial": eff,
		})

	case "spatial/apply-preset":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			BranchIdx int  `json:"branchIdx"`
			Clear     bool `json:"clear"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		s.devMu.Lock()
		defer s.devMu.Unlock()
		gd = s.currentGameData()
		mDef = gd.MapsByID[mapID]
		if mDef == nil || req.BranchIdx < 0 || req.BranchIdx >= len(mDef.Branches) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效地图或分支索引"})
			return
		}
		cpMap := cloneMapDef(mDef)
		if req.Clear {
			cpMap.Branches[req.BranchIdx].Spatial = config.MapSpatial{
				Width:       90,
				Height:      90,
				Landmarks:   cpMap.Branches[req.BranchIdx].Spatial.Landmarks,
				ChestPoints: cpMap.Branches[req.BranchIdx].Spatial.ChestPoints,
			}
		} else {
			_, preset, _ := computeEffectiveMapSpatial(mDef, req.BranchIdx)
			preset.Landmarks = cpMap.Branches[req.BranchIdx].Spatial.Landmarks
			cpMap.Branches[req.BranchIdx].Spatial = preset
		}
		mapPath := filepath.Join(gd.DataDir, "maps", fmt.Sprintf("map_%02d.json", mapID))
		nextGD, err := s.commitDevDataChange([]string{mapPath}, func(cur *config.GameData) error {
			return config.SaveMapDef(cur.DataDir, cur, cpMap)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		eff, _, custom := computeEffectiveMapSpatial(nextGD.MapsByID[mapID], req.BranchIdx)
		writeJSON(w, http.StatusOK, map[string]any{
			"saved":            true,
			"hasCustomSpatial": custom,
			"effectiveSpatial": eff,
		})

	case "spawns":
		if r.Method != http.MethodPut {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			BranchIdx  int `json:"branchIdx"`
			ItemSpawns []struct {
				AreaStage  int      `json:"areaStage"`
				Count      int      `json:"count"`
				SpawnTier  string   `json:"spawnTier"`
				TemplateID string   `json:"templateId"`
				Flags      []string `json:"flags,omitempty"`
				Effect     *int     `json:"effect,omitempty"`
				Stack      *int     `json:"stack,omitempty"`
			} `json:"itemSpawns"`
			NPCSpawns map[int]int `json:"npcSpawns"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}

		s.devMu.Lock()
		defer s.devMu.Unlock()
		gd = s.currentGameData()
		mDef = gd.MapsByID[mapID]
		if mDef == nil || req.BranchIdx < 0 || req.BranchIdx >= len(mDef.Branches) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效地图或分支索引"})
			return
		}

		cpMap := cloneMapDef(mDef)
		newSpawns := make([]config.MapItemSpawn, 0, len(req.ItemSpawns))
		for idx, in := range req.ItemSpawns {
			tid := strings.TrimSpace(in.TemplateID)
			tmpl := gd.TemplatesByID[tid]
			if tmpl == nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": fmt.Sprintf("第 %d 条掉落引用了不存在的 templateId: %s", idx+1, tid)})
				return
			}
			cnt := in.Count
			if cnt < 0 {
				cnt = 0
			}
			tier := strings.TrimSpace(in.SpawnTier)
			switch tier {
			case "", "ground", "chest", "large_chest", "small_chest", "ground_forced":
				if tier == "" {
					tier = "ground"
				}
			default:
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": fmt.Sprintf("无效 spawnTier: %s", tier)})
				return
			}
			inst := tmpl.NewInstance()
			if in.Effect != nil {
				inst.Effect = *in.Effect
			}
			if in.Stack != nil {
				inst.Stack = *in.Stack
			}
			if in.Flags != nil {
				inst.Flags = append([]string(nil), in.Flags...)
			}
			newSpawns = append(newSpawns, config.MapItemSpawn{
				AreaStage: in.AreaStage,
				Count:     cnt,
				SpawnTier: tier,
				Item:      inst,
			})
		}
		cpMap.Branches[req.BranchIdx].ItemSpawns = newSpawns
		if req.NPCSpawns != nil {
			cleanNpc := make(map[int]int)
			for nid, cnt := range req.NPCSpawns {
				if cnt > 0 && nid > 0 {
					cleanNpc[nid] = cnt
				}
			}
			cpMap.Branches[req.BranchIdx].NPCSpawns = cleanNpc
		}

		mapPath := filepath.Join(gd.DataDir, "maps", fmt.Sprintf("map_%02d.json", mapID))
		nextGD, err := s.commitDevDataChange([]string{mapPath}, func(cur *config.GameData) error {
			return config.SaveMapDef(cur.DataDir, cur, cpMap)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"saved":          true,
			"resolvedSpawns": resolveSpawnsView(nextGD, nextGD.MapsByID[mapID].Branches[req.BranchIdx].ItemSpawns),
			"npcSpawns":      nextGD.MapsByID[mapID].Branches[req.BranchIdx].NPCSpawns,
		})

	case "rebalance-loot":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			BranchIdx           int     `json:"branchIdx"`
			RareEffectMin       int     `json:"rareEffectMin"`
			SmallChestEffectMin int     `json:"smallChestEffectMin"`
			RareMaxCount        int     `json:"rareMaxCount"`
			CountScale          float64 `json:"countScale"`
			DryRun              bool    `json:"dryRun"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}
		if req.RareEffectMin <= 0 {
			req.RareEffectMin = 120
		}
		if req.SmallChestEffectMin < 0 {
			req.SmallChestEffectMin = 0
		}
		if req.RareMaxCount <= 0 {
			req.RareMaxCount = 2
		}
		if req.CountScale <= 0 {
			req.CountScale = 1.0
		}

		s.devMu.Lock()
		defer s.devMu.Unlock()
		gd = s.currentGameData()
		mDef = gd.MapsByID[mapID]
		if mDef == nil || req.BranchIdx < 0 || req.BranchIdx >= len(mDef.Branches) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效地图或分支索引"})
			return
		}

		origSpawns := mDef.Branches[req.BranchIdx].ItemSpawns
		beforeStats := summarizeSpawnsStats(gd, origSpawns)
		nextSpawns := make([]config.MapItemSpawn, len(origSpawns))
		for i, sp := range origSpawns {
			cp := config.MapItemSpawn{
				AreaStage: sp.AreaStage,
				Count:     sp.Count,
				SpawnTier: sp.SpawnTier,
				Item:      sp.Item.Clone(),
			}
			_ = gd.ResolveItemSpec(&cp.Item, "", "")
			if !strings.HasPrefix(cp.Item.Kind, "TO") && cp.Count > 0 {
				if math.Abs(req.CountScale-1.0) > 1e-4 {
					cp.Count = int(math.Max(1, math.Round(float64(cp.Count)*req.CountScale)))
				}
				isGear := strings.HasPrefix(cp.Item.Kind, "W") || strings.HasPrefix(cp.Item.Kind, "D") || strings.HasPrefix(cp.Item.Kind, "A")
				switch {
				case cp.Item.Effect >= req.RareEffectMin*2 || (isGear && cp.Item.Effect >= req.RareEffectMin && cp.Count <= req.RareMaxCount):
					cp.SpawnTier = "large_chest"
				case cp.Item.Effect >= req.SmallChestEffectMin || isGear:
					cp.SpawnTier = "small_chest"
				default:
					cp.SpawnTier = "ground_forced"
				}
			}
			nextSpawns[i] = cp
		}
		afterStats := summarizeSpawnsStats(gd, nextSpawns)

		if req.DryRun {
			writeJSON(w, http.StatusOK, map[string]any{
				"beforeStats":   beforeStats,
				"afterStats":    afterStats,
				"previewSpawns": resolveSpawnsView(gd, nextSpawns),
				"saved":         false,
			})
			return
		}

		cpMap := cloneMapDef(mDef)
		cpMap.Branches[req.BranchIdx].ItemSpawns = nextSpawns
		mapPath := filepath.Join(gd.DataDir, "maps", fmt.Sprintf("map_%02d.json", mapID))
		nextGD, err := s.commitDevDataChange([]string{mapPath}, func(cur *config.GameData) error {
			return config.SaveMapDef(cur.DataDir, cur, cpMap)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"beforeStats":   beforeStats,
			"afterStats":    afterStats,
			"previewSpawns": resolveSpawnsView(nextGD, nextGD.MapsByID[mapID].Branches[req.BranchIdx].ItemSpawns),
			"saved":         true,
		})

	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知地图开发接口"})
	}
}

func cloneNpcCatalog(src *config.NpcCatalog) *config.NpcCatalog {
	raw, _ := json.Marshal(src)
	var cp config.NpcCatalog
	_ = json.Unmarshal(raw, &cp)
	return &cp
}

func validateAndNormalizeNpcInput(gd *config.GameData, in *config.NpcDef) error {
	if strings.TrimSpace(in.Name) == "" {
		return fmt.Errorf("NPC 名称不能为空")
	}
	if in.TypeID <= 0 {
		in.TypeID = 90
	}
	if in.Stats.MaxHP <= 0 {
		in.Stats.MaxHP = 500
	}
	if in.Stats.HP <= 0 {
		in.Stats.HP = in.Stats.MaxHP
	}
	if in.Stats.MaxSP <= 0 {
		in.Stats.MaxSP = 200
	}
	if in.AIProfile.Tier == "" {
		in.AIProfile.Tier = "minion"
	}
	if in.Gender == "" {
		in.Gender = "f"
	}
	resolveSlot := func(p *config.ItemSpec, slot string) error {
		if p == nil || (p.TemplateID == "" && p.Name == "") {
			return nil
		}
		return gd.ResolveItemSpec(p, "dev:npc", slot)
	}
	if err := resolveSlot(in.Equipment.Weapon, "weapon"); err != nil {
		return err
	}
	if err := resolveSlot(in.Equipment.Body, "body"); err != nil {
		return err
	}
	if err := resolveSlot(in.Equipment.Head, "head"); err != nil {
		return err
	}
	if err := resolveSlot(in.Equipment.Arm, "arm"); err != nil {
		return err
	}
	if err := resolveSlot(in.Equipment.Foot, "foot"); err != nil {
		return err
	}
	if err := resolveSlot(in.Equipment.Accessory, "accessory"); err != nil {
		return err
	}
	for i := range in.Inventory {
		if err := gd.ResolveItemSpec(&in.Inventory[i], "dev:npc", fmt.Sprintf("inv=%d", i)); err != nil {
			return err
		}
	}
	for i := range in.Drops {
		if err := gd.ResolveItemSpec(&in.Drops[i], "dev:npc", fmt.Sprintf("drop=%d", i)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) handleDevNpcs(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	gd := s.currentGameData()
	switch r.Method {
	case http.MethodGet:
		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		tier := strings.TrimSpace(r.URL.Query().Get("tier"))
		var out []config.NpcDef
		for _, n := range gd.NPCs.NPCs {
			if tier != "" && n.AIProfile.Tier != tier {
				continue
			}
			if q != "" {
				if !strings.Contains(strings.ToLower(n.Name), q) &&
					!strings.Contains(strconv.Itoa(n.ID), q) &&
					!strings.Contains(strconv.Itoa(n.TypeID), q) {
					continue
				}
			}
			out = append(out, n)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"npcs":      out,
			"total":     len(out),
			"evolveMap": gd.NPCs.EvolveMap,
		})

	case http.MethodPost:
		var req config.NpcDef
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}
		s.devMu.Lock()
		defer s.devMu.Unlock()
		gd = s.currentGameData()
		if err := validateAndNormalizeNpcInput(gd, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		cpCat := cloneNpcCatalog(&gd.NPCs)
		maxID := 0
		for _, n := range cpCat.NPCs {
			if n.ID > maxID {
				maxID = n.ID
			}
			if req.ID > 0 && n.ID == req.ID {
				writeJSON(w, http.StatusConflict, map[string]any{"error": fmt.Sprintf("NPC ID %d 已存在", req.ID)})
				return
			}
		}
		if req.ID <= 0 {
			req.ID = maxID + 1
		}
		cpCat.NPCs = append(cpCat.NPCs, req)
		sort.Slice(cpCat.NPCs, func(i, j int) bool { return cpCat.NPCs[i].ID < cpCat.NPCs[j].ID })
		npcPath := filepath.Join(gd.DataDir, "npcs.json")
		nextGD, err := s.commitDevDataChange([]string{npcPath}, func(cur *config.GameData) error {
			return config.SaveNpcCatalog(cur.DataDir, cur, cpCat)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"npc":   nextGD.NPCsByID[req.ID],
			"saved": true,
		})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (s *Server) handleDevNpcDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	idStr := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/dev/npcs/"), "/")
	npcID, err := strconv.Atoi(idStr)
	if err != nil || npcID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效 NPC ID"})
		return
	}

	s.devMu.Lock()
	defer s.devMu.Unlock()
	gd := s.currentGameData()
	cpCat := cloneNpcCatalog(&gd.NPCs)
	idx := -1
	for i := range cpCat.NPCs {
		if cpCat.NPCs[i].ID == npcID {
			idx = i
			break
		}
	}
	if idx < 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "NPC 模板不存在"})
		return
	}
	npcPath := filepath.Join(gd.DataDir, "npcs.json")

	switch r.Method {
	case http.MethodPut:
		var req config.NpcDef
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}
		req.ID = npcID
		if err := validateAndNormalizeNpcInput(gd, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		cpCat.NPCs[idx] = req
		nextGD, err := s.commitDevDataChange([]string{npcPath}, func(cur *config.GameData) error {
			return config.SaveNpcCatalog(cur.DataDir, cur, cpCat)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"npc": nextGD.NPCsByID[npcID], "saved": true})

	case http.MethodDelete:
		cpCat.NPCs = append(cpCat.NPCs[:idx], cpCat.NPCs[idx+1:]...)
		if _, err := s.commitDevDataChange([]string{npcPath}, func(cur *config.GameData) error {
			return config.SaveNpcCatalog(cur.DataDir, cur, cpCat)
		}); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": npcID})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func collectDomainItems(gd *config.GameData, category string) []config.ItemTemplate {
	var items []config.ItemTemplate
	for _, t := range gd.Templates {
		if t == nil {
			continue
		}
		dom, _ := config.CatalogDomainForKind(t.Kind)
		if dom == category {
			items = append(items, *t)
		}
	}
	return items
}

func (s *Server) handleDevItems(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req config.ItemTemplate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Kind = strings.TrimSpace(req.Kind)
	if req.Name == "" || req.Kind == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "物品名称与 kind 不能为空"})
		return
	}
	if req.TemplateID == "" {
		req.TemplateID = config.GenerateTemplateID(req.Name, req.Kind, req.Effect, req.Flags, req.Meta)
	}
	if err := req.Compile(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "模板字段校验失败: " + err.Error()})
		return
	}

	s.devMu.Lock()
	defer s.devMu.Unlock()
	gd := s.currentGameData()
	if gd.TemplatesByID[req.TemplateID] != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": fmt.Sprintf("templateId %q 已存在", req.TemplateID)})
		return
	}
	category, _ := config.CatalogDomainForKind(req.Kind)
	items := append(collectDomainItems(gd, category), req)
	domainPath := filepath.Join(gd.DataDir, "items", category+".json")
	nextGD, err := s.commitDevDataChange([]string{domainPath}, func(cur *config.GameData) error {
		return config.SaveItemCatalogDomain(cur.DataDir, category, items)
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"template": nextGD.TemplatesByID[req.TemplateID],
		"category": category,
		"saved":    true,
	})
}

func (s *Server) handleDevItemDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	templateID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/dev/items/"), "/")
	if templateID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "缺少 templateId"})
		return
	}

	s.devMu.Lock()
	defer s.devMu.Unlock()
	gd := s.currentGameData()
	existing := gd.TemplatesByID[templateID]
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "物品模板不存在"})
		return
	}
	oldCat, _ := config.CatalogDomainForKind(existing.Kind)
	oldPath := filepath.Join(gd.DataDir, "items", oldCat+".json")

	switch r.Method {
	case http.MethodPut:
		var req config.ItemTemplate
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
			return
		}
		req.TemplateID = templateID
		req.Name = strings.TrimSpace(req.Name)
		req.Kind = strings.TrimSpace(req.Kind)
		if req.Name == "" || req.Kind == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "物品名称与 kind 不能为空"})
			return
		}
		if err := req.Compile(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "模板字段校验失败: " + err.Error()})
			return
		}
		newCat, _ := config.CatalogDomainForKind(req.Kind)
		newPath := filepath.Join(gd.DataDir, "items", newCat+".json")

		var backups []string
		backups = append(backups, oldPath)
		if newCat != oldCat {
			backups = append(backups, newPath)
		}

		nextGD, err := s.commitDevDataChange(backups, func(cur *config.GameData) error {
			if newCat == oldCat {
				items := collectDomainItems(cur, oldCat)
				for i := range items {
					if items[i].TemplateID == templateID {
						items[i] = req
						break
					}
				}
				return config.SaveItemCatalogDomain(cur.DataDir, oldCat, items)
			}
			oldItems := collectDomainItems(cur, oldCat)
			filtered := make([]config.ItemTemplate, 0, len(oldItems))
			for _, it := range oldItems {
				if it.TemplateID != templateID {
					filtered = append(filtered, it)
				}
			}
			if err := config.SaveItemCatalogDomain(cur.DataDir, oldCat, filtered); err != nil {
				return err
			}
			newItems := append(collectDomainItems(cur, newCat), req)
			return config.SaveItemCatalogDomain(cur.DataDir, newCat, newItems)
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"template": nextGD.TemplatesByID[templateID],
			"category": newCat,
			"saved":    true,
		})

	case http.MethodDelete:
		force := r.URL.Query().Get("force") == "true" || r.URL.Query().Get("force") == "1"
		refs := gd.WhereUsed[templateID]
		if len(refs) > 0 && !force {
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":     fmt.Sprintf("模板仍被 %d 处配置引用，请改用「标记废弃 (deprecated)」或传 ?force=true 强制移除", len(refs)),
				"whereUsed": refs,
			})
			return
		}
		oldItems := collectDomainItems(gd, oldCat)
		filtered := make([]config.ItemTemplate, 0, len(oldItems))
		for _, it := range oldItems {
			if it.TemplateID != templateID {
				filtered = append(filtered, it)
			}
		}
		if _, err := s.commitDevDataChange([]string{oldPath}, func(cur *config.GameData) error {
			return config.SaveItemCatalogDomain(cur.DataDir, oldCat, filtered)
		}); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": templateID})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}
