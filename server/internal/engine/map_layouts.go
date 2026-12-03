package engine

import (
	"fmt"
	"math"

	"dts2d/internal/config"
)

// BiomeForMapID returns the canonical visual biome ID matching client assets.ts MAP_BIOME_TABLE.
func BiomeForMapID(mapID int) string {
	switch mapID {
	case 0, 1, 24, 34:
		return "moonless"
	case 2, 7, 11, 12, 14, 17, 18, 20, 21, 27:
		return "school_urban"
	case 3, 23:
		return "snow_frost"
	case 4, 9, 10, 13, 26:
		return "wasteland_grave"
	case 5, 19, 28, 30, 31, 32:
		return "scifi_facility"
	case 6, 16, 22, 25, 29, 33:
		return "daisy_forest"
	case 8, 15:
		return "shrine_eastern"
	default:
		return "moonless"
	}
}

func rotateRectAboutCenter(x, y, w, h float64, rot int) (float64, float64, float64, float64) {
	switch rot & 3 {
	case 1: // 90 deg CW around (45, 45)
		cx, cy := x+w*0.5-MapCenter, y+h*0.5-MapCenter
		ncx, ncy := MapCenter-cy, MapCenter+cx
		return ncx - h*0.5, ncy - w*0.5, h, w
	case 2: // 180 deg around (45, 45)
		return MapSize - (x + w), MapSize - (y + h), w, h
	case 3: // 270 deg CW around (45, 45)
		cx, cy := x+w*0.5-MapCenter, y+h*0.5-MapCenter
		ncx, ncy := MapCenter+cy, MapCenter-cx
		return ncx - h*0.5, ncy - w*0.5, h, w
	default:
		return x, y, w, h
	}
}

func rotatePointAboutCenter(x, y float64, rot int) (float64, float64) {
	dx, dy := x-MapCenter, y-MapCenter
	switch rot & 3 {
	case 1:
		return MapCenter - dy, MapCenter + dx
	case 2:
		return MapCenter - dx, MapCenter - dy
	case 3:
		return MapCenter + dy, MapCenter - dx
	default:
		return x, y
	}
}

func addBuildingRoom(
	obs *[]config.RectObstacle,
	scenery *[]config.SceneryProp,
	idPrefix, wallStyle, floorKind, floorStyle, label string,
	x, y, w, h float64,
	wallThick, doorWidth float64,
	doorSides ...string,
) {
	doors := make(map[string]bool, len(doorSides))
	for _, s := range doorSides {
		doors[s] = true
	}
	*scenery = append(*scenery, config.SceneryProp{
		ID:    idPrefix + "_floor",
		Kind:  floorKind,
		Style: floorStyle,
		Label: label,
		X:     x,
		Y:     y,
		W:     w,
		H:     h,
	})

	t := wallThick
	if t <= 0 {
		t = 1.0
	}
	dw := doorWidth
	if dw <= 0 {
		dw = 3.4
	}

	// North wall
	if doors["N"] && w > dw+2.0 {
		seg := (w - dw) * 0.5
		*obs = append(*obs,
			config.RectObstacle{ID: idPrefix + "_nw", Kind: "wall", Style: wallStyle, X: x, Y: y, W: seg, H: t},
			config.RectObstacle{ID: idPrefix + "_ne", Kind: "wall", Style: wallStyle, X: x + w - seg, Y: y, W: seg, H: t},
		)
	} else {
		*obs = append(*obs, config.RectObstacle{ID: idPrefix + "_n", Kind: "wall", Style: wallStyle, X: x, Y: y, W: w, H: t})
	}

	// South wall
	if doors["S"] && w > dw+2.0 {
		seg := (w - dw) * 0.5
		*obs = append(*obs,
			config.RectObstacle{ID: idPrefix + "_sw", Kind: "wall", Style: wallStyle, X: x, Y: y + h - t, W: seg, H: t},
			config.RectObstacle{ID: idPrefix + "_se", Kind: "wall", Style: wallStyle, X: x + w - seg, Y: y + h - t, W: seg, H: t},
		)
	} else {
		*obs = append(*obs, config.RectObstacle{ID: idPrefix + "_s", Kind: "wall", Style: wallStyle, X: x, Y: y + h - t, W: w, H: t})
	}

	// West wall (between N and S inner spans)
	innerH := h - 2*t
	if innerH > 0.5 {
		if doors["W"] && innerH > dw+1.2 {
			seg := (innerH - dw) * 0.5
			*obs = append(*obs,
				config.RectObstacle{ID: idPrefix + "_wn", Kind: "wall", Style: wallStyle, X: x, Y: y + t, W: t, H: seg},
				config.RectObstacle{ID: idPrefix + "_ws", Kind: "wall", Style: wallStyle, X: x, Y: y + h - t - seg, W: t, H: seg},
			)
		} else {
			*obs = append(*obs, config.RectObstacle{ID: idPrefix + "_w", Kind: "wall", Style: wallStyle, X: x, Y: y + t, W: t, H: innerH})
		}

		// East wall
		if doors["E"] && innerH > dw+1.2 {
			seg := (innerH - dw) * 0.5
			*obs = append(*obs,
				config.RectObstacle{ID: idPrefix + "_en", Kind: "wall", Style: wallStyle, X: x + w - t, Y: y + t, W: t, H: seg},
				config.RectObstacle{ID: idPrefix + "_es", Kind: "wall", Style: wallStyle, X: x + w - t, Y: y + h - t - seg, W: t, H: seg},
			)
		} else {
			*obs = append(*obs, config.RectObstacle{ID: idPrefix + "_e", Kind: "wall", Style: wallStyle, X: x + w - t, Y: y + t, W: t, H: innerH})
		}
	}
}

func pointClearOfObstaclesList(obs []config.RectObstacle, x, y, r float64) bool {
	for _, ob := range obs {
		nx := math.Max(ob.X, math.Min(x, ob.X+ob.W))
		ny := math.Max(ob.Y, math.Min(y, ob.Y+ob.H))
		dx, dy := x-nx, y-ny
		if dx*dx+dy*dy < r*r {
			return false
		}
	}
	return true
}

// BuildDefaultMapSpatial synthesizes a biome-authentic architectural layout with enterable rooms,
// courtyard props, scenery floors/roads/ponds, stealth bushes, and guaranteed center/test safety.
func BuildDefaultMapSpatial(meta ActiveMapMeta) config.MapSpatial {
	biome := BiomeForMapID(meta.ID)
	rot := meta.ID % 4
	if meta.ID == 0 {
		rot = 0
	}

	var obs []config.RectObstacle
	var bushes []config.RectObstacle
	var scenery []config.SceneryProp
	var chestPts []config.Vec2
	prefix := fmt.Sprintf("m%d", meta.ID)

	addCover := func(id, kind, style string, x, y, w, h float64) {
		obs = append(obs, config.RectObstacle{ID: prefix + "_" + id, Kind: kind, Style: style, X: x, Y: y, W: w, H: h})
	}
	addBush := func(id string, x, y, w, h float64) {
		bushes = append(bushes, config.RectObstacle{ID: prefix + "_" + id, Kind: "bush", X: x, Y: y, W: w, H: h})
	}
	addScenery := func(id, kind, style, label string, x, y, w, h float64) {
		scenery = append(scenery, config.SceneryProp{ID: prefix + "_" + id, Kind: kind, Style: style, Label: label, X: x, Y: y, W: w, H: h})
	}

	switch biome {
	case "school_urban":
		addScenery("road_ns", "road", "asphalt", "", 41, 4, 8, 82)
		addScenery("road_ew", "road", "asphalt", "", 4, 41, 82, 8)
		addScenery("plaza", "plaza", "urban", "中庭广场", 35, 35, 20, 20)

		// NW Teaching Wing (enterable via S & E doorways)
		addBuildingRoom(&obs, &scenery, prefix+"_nw_hall", "urban_wall", "floor_tile", "urban", "教学楼", 11, 11, 16, 13, 1.0, 3.6, "S", "E")
		addCover("nw_desk1", "cover", "school_desk", 14, 15, 2.8, 1.8)
		addCover("nw_desk2", "cover", "school_desk", 21, 15, 2.8, 1.8)
		chestPts = append(chestPts, config.Vec2{X: 19, Y: 19.5})

		// SE Store / Annex (enterable via N & W doorways)
		addBuildingRoom(&obs, &scenery, prefix+"_se_annex", "urban_wall", "floor_wood", "urban", "社团活动室", 63, 64, 15, 13, 1.0, 3.6, "N", "W")
		addCover("se_desk1", "cover", "school_desk", 66, 67.5, 2.8, 1.8)
		addCover("se_desk2", "cover", "school_desk", 72, 72.5, 2.8, 1.8)
		chestPts = append(chestPts, config.Vec2{X: 72.5, Y: 68})

		// NE Courtyard & optional Clear Water Pool (Map 7)
		if meta.ID == 7 {
			addScenery("pond_ne", "water_pond", "clear", "清水池", 62, 13, 15, 11)
			addCover("ne_pav1", "pillar", "stone", 60, 12, 2.0, 2.0)
			addCover("ne_pav2", "pillar", "stone", 77, 25, 2.0, 2.0)
		} else {
			addScenery("ne_garden", "flower_bed", "urban", "", 63, 13, 14, 10)
			addCover("ne_cover1", "cover", "school_desk", 64, 25, 3.4, 2.4)
			addCover("ne_cover2", "cover", "school_desk", 73, 14, 2.8, 2.8)
		}
		chestPts = append(chestPts, config.Vec2{X: 18, Y: 72})

		// SW Covered Bus Shelter / Plaza Cover
		addCover("sw_wall1", "wall", "urban_wall", 14, 65, 10, 1.1)
		addCover("sw_wall2", "wall", "urban_wall", 14, 66.1, 1.1, 8.5)
		addCover("sw_bench", "cover", "school_desk", 21, 71, 3.0, 2.0)

		addBush("bush_n", 42, 12, 6, 4.5)
		addBush("bush_s", 42, 73.5, 6, 4.5)
		addBush("bush_w", 12, 42.5, 4.5, 6)
		addBush("bush_e", 73.5, 42.5, 4.5, 6)
		addBush("bush_ne", 57, 16, 4.5, 4.5)
		addBush("bush_sw", 28, 70, 5.0, 4.2)

	case "daisy_forest":
		addScenery("path_ns", "road", "dirt", "", 42, 6, 6, 78)
		addScenery("path_ew", "road", "dirt", "", 6, 42, 78, 6)
		addScenery("glade", "plaza", "meadow", "林间空地", 36, 36, 18, 18)
		addScenery("flower_nw", "flower_bed", "daisy", "", 13, 30, 10, 6)
		addScenery("flower_se", "flower_bed", "daisy", "", 66, 56, 10, 6)

		// West Ranger Cabin & East Observatory Lodge
		addBuildingRoom(&obs, &scenery, prefix+"_cabin_nw", "wood_wall", "floor_wood", "forest", "林间木屋", 12, 12, 14, 12, 1.0, 3.4, "S", "E")
		chestPts = append(chestPts, config.Vec2{X: 19, Y: 18})
		addBuildingRoom(&obs, &scenery, prefix+"_lodge_se", "wood_wall", "floor_wood", "forest", "守林小屋", 64, 65, 14, 12, 1.0, 3.4, "N", "W")
		chestPts = append(chestPts, config.Vec2{X: 71, Y: 71})
		chestPts = append(chestPts, config.Vec2{X: 71, Y: 19})

		// Forest Trees & Mossy Boulders
		addCover("tree_ne1", "tree", "pine", 65, 14, 3.0, 3.0)
		addCover("tree_ne2", "tree", "oak", 75, 22, 3.2, 3.2)
		addCover("tree_sw1", "tree", "oak", 14, 67, 3.2, 3.2)
		addCover("tree_sw2", "tree", "pine", 23, 74, 3.0, 3.0)
		addCover("stone_mid1", "cover", "forest_stone", 30, 26, 3.2, 2.8)
		addCover("stone_mid2", "cover", "forest_stone", 58, 60, 3.2, 2.8)
		addCover("stone_e", "cover", "forest_stone", 62, 30, 2.8, 2.8)

		addBush("bush_n", 42, 13, 6, 4.5)
		addBush("bush_s", 42, 72.5, 6, 4.5)
		addBush("bush_w", 12, 42.5, 4.5, 6)
		addBush("bush_e", 73.5, 42.5, 4.5, 6)
		addBush("bush_nw_f", 29, 14, 5.5, 4.5)
		addBush("bush_ne_f", 57, 22, 5.5, 4.5)
		addBush("bush_sw_f", 16, 56, 5.5, 4.5)
		addBush("bush_se_f", 55, 73, 5.5, 4.5)

	case "shrine_eastern":
		addScenery("approach_ns", "floor_stone", "shrine_path", "参道", 41, 8, 8, 74)
		addScenery("plaza", "plaza", "shrine", "神社前庭", 35, 35, 20, 20)
		addScenery("torii_s", "torii_gate", "vermilion", "大鸟居", 39, 57, 12, 2.4)
		addScenery("pond_sw", "water_pond", "koi", "御手洗池", 14, 62, 13, 10)

		// Main North Shrine Hall
		addBuildingRoom(&obs, &scenery, prefix+"_shrine_main", "shrine_wall", "floor_shrine", "shrine", "本殿", 31, 9, 28, 15, 1.0, 4.8, "S", "E", "W")
		addCover("shrine_altar", "cover", "shrine_pillar", 43, 13.5, 4.0, 2.4)
		chestPts = append(chestPts, config.Vec2{X: 36, Y: 15}, config.Vec2{X: 54, Y: 15})

		// Side Lantern Pillars & Offering Pavilions
		addCover("lantern_nw", "pillar", "shrine_pillar", 33, 28, 2.4, 2.4)
		addCover("lantern_ne", "pillar", "shrine_pillar", 54.6, 28, 2.4, 2.4)
		addCover("lantern_sw", "pillar", "shrine_pillar", 33, 58, 2.4, 2.4)
		addCover("lantern_se", "pillar", "shrine_pillar", 54.6, 58, 2.4, 2.4)

		addBuildingRoom(&obs, &scenery, prefix+"_kagura_e", "shrine_wall", "floor_wood", "shrine", "神乐殿", 64, 62, 14, 13, 1.0, 3.4, "N", "W")
		chestPts = append(chestPts, config.Vec2{X: 71, Y: 68.5})

		addCover("tree_nw", "tree", "sakura", 14, 16, 3.4, 3.4)
		addCover("tree_ne", "tree", "sakura", 72, 16, 3.4, 3.4)

		addBush("bush_w", 12, 42, 4.8, 6.2)
		addBush("bush_e", 73.2, 42, 4.8, 6.2)
		addBush("bush_nw", 18, 28, 5.5, 4.5)
		addBush("bush_ne", 66, 28, 5.5, 4.5)
		addBush("bush_s", 42, 74, 6.0, 4.5)

	case "scifi_facility":
		addScenery("corr_ns", "floor_metal", "corridor", "", 41, 6, 8, 78)
		addScenery("corr_ew", "floor_metal", "corridor", "", 6, 41, 78, 8)
		addScenery("helipad", "helipad", "tech", "战术起降坪", 36, 36, 18, 18)

		// NW Reactor Lab & SE Containment Bay
		addBuildingRoom(&obs, &scenery, prefix+"_bay_nw", "scifi_bulkhead", "floor_metal", "lab", "控制舱室", 11, 11, 16, 14, 1.1, 3.8, "S", "E")
		addCover("bay_nw_c1", "cover", "scifi_unit", 15, 16, 3.0, 2.4)
		chestPts = append(chestPts, config.Vec2{X: 22.5, Y: 19.5})

		addBuildingRoom(&obs, &scenery, prefix+"_bay_se", "scifi_bulkhead", "floor_metal", "containment", "收容区段", 63, 63, 16, 14, 1.1, 3.8, "N", "W")
		addCover("bay_se_c1", "cover", "scifi_unit", 71, 69, 3.0, 2.4)
		chestPts = append(chestPts, config.Vec2{X: 67.5, Y: 67.5})

		// NE & SW Hardened Cover Bulkheads
		addCover("ne_bulk_h", "wall", "scifi_bulkhead", 62, 14, 13, 1.1)
		addCover("ne_bulk_v", "wall", "scifi_bulkhead", 74, 15.1, 1.1, 10)
		addCover("ne_rack", "cover", "scifi_unit", 65, 20, 3.2, 2.6)
		chestPts = append(chestPts, config.Vec2{X: 70, Y: 23})

		addCover("sw_bulk_h", "wall", "scifi_bulkhead", 14, 74, 13, 1.1)
		addCover("sw_bulk_v", "wall", "scifi_bulkhead", 14, 63, 1.1, 11)
		addCover("sw_rack", "cover", "scifi_unit", 21, 66, 3.2, 2.6)

		addBush("bush_n", 42, 13, 6, 4.2)
		addBush("bush_s", 42, 72.8, 6, 4.2)
		addBush("bush_w", 12, 42.5, 4.2, 6)
		addBush("bush_e", 73.8, 42.5, 4.2, 6)
		addBush("bush_mid1", 29, 29, 4.2, 4.2)
		addBush("bush_mid2", 57, 57, 4.2, 4.2)

	case "snow_frost":
		addScenery("snow_plaza", "snow_plaza", "frost", "冰雪中庭", 35, 35, 20, 20)
		addScenery("snow_path_ns", "road", "snow", "", 42, 6, 6, 78)
		addScenery("frozen_pond", "water_pond", "ice", "结冰湖面", 13, 62, 14, 11)

		addBuildingRoom(&obs, &scenery, prefix+"_cottage_nw", "snow_wall", "floor_wood", "frost", "木屋宿所", 12, 12, 15, 13, 1.0, 3.6, "S", "E")
		addCover("bench_nw", "cover", "snow_bench", 16, 17, 3.0, 2.0)
		chestPts = append(chestPts, config.Vec2{X: 22.5, Y: 20})

		addBuildingRoom(&obs, &scenery, prefix+"_cottage_se", "snow_wall", "floor_wood", "frost", "暖房哨所", 63, 64, 15, 13, 1.0, 3.6, "N", "W")
		addCover("bench_se", "cover", "snow_bench", 71, 69, 3.0, 2.0)
		chestPts = append(chestPts, config.Vec2{X: 67.5, Y: 68})

		addCover("pine_ne1", "tree", "snow_pine", 65, 16, 3.2, 3.2)
		addCover("pine_ne2", "tree", "snow_pine", 74, 24, 3.2, 3.2)
		addCover("bench_ne", "cover", "snow_bench", 62, 26, 3.4, 2.2)
		chestPts = append(chestPts, config.Vec2{X: 70, Y: 20})

		addBush("bush_n", 42, 13, 6, 4.5)
		addBush("bush_s", 42, 72.5, 6, 4.5)
		addBush("bush_w", 12, 42, 4.5, 6)
		addBush("bush_e", 73.5, 42, 4.5, 6)
		addBush("bush_ne", 56, 16, 5.0, 4.5)
		addBush("bush_sw", 29, 70, 5.0, 4.5)

	case "wasteland_grave":
		addScenery("ruin_pad", "ruin_pad", "grave", "遗迹荒坛", 35, 35, 20, 20)
		addScenery("causeway_ew", "floor_stone", "cracked", "", 8, 42, 74, 6)

		// Broken Ruins NW & SE
		addBuildingRoom(&obs, &scenery, prefix+"_ruin_nw", "ruin_wall", "floor_stone", "cracked", "残破遗迹", 12, 12, 15, 13, 1.1, 4.2, "S", "E", "N")
		addCover("mono_nw", "cover", "grave_monolith", 18, 17, 2.8, 2.8)
		chestPts = append(chestPts, config.Vec2{X: 15.5, Y: 21})

		addBuildingRoom(&obs, &scenery, prefix+"_ruin_se", "ruin_wall", "floor_stone", "cracked", "墓碑回廊", 63, 64, 15, 13, 1.1, 4.2, "N", "W", "S")
		addCover("mono_se", "cover", "grave_monolith", 69, 69, 2.8, 2.8)
		chestPts = append(chestPts, config.Vec2{X: 74, Y: 68})

		// Monolith Clusters in NE & SW
		addCover("mono_ne1", "pillar", "grave_monolith", 63, 15, 3.0, 3.0)
		addCover("mono_ne2", "pillar", "grave_monolith", 73, 21, 3.0, 3.0)
		addCover("mono_ne3", "cover", "grave_monolith", 64, 27, 3.4, 2.4)
		addCover("mono_sw1", "pillar", "grave_monolith", 15, 65, 3.0, 3.0)
		addCover("mono_sw2", "pillar", "grave_monolith", 24, 73, 3.0, 3.0)
		chestPts = append(chestPts, config.Vec2{X: 69, Y: 18})

		addBush("bush_n", 42, 13, 6, 4.5)
		addBush("bush_s", 42, 72.5, 6, 4.5)
		addBush("bush_w", 12, 42, 4.5, 6)
		addBush("bush_e", 73.5, 42, 4.5, 6)
		addBush("bush_nw", 29, 20, 4.5, 4.5)
		addBush("bush_se", 56, 65, 4.5, 4.5)

	default: // "moonless"
		addScenery("runic_arena", "runic_circle", "moonless", "无月核心阵", 35, 35, 20, 20)
		addScenery("axis_ns", "floor_stone", "moonless", "", 42.5, 8, 5, 74)
		addScenery("axis_ew", "floor_stone", "moonless", "", 8, 42.5, 74, 5)

		// Symmetrical corner bunkers keeping (30..32,30) & (42..48, 12..18) completely clear for tests
		addBuildingRoom(&obs, &scenery, prefix+"_bunk_nw", "moonless_wall", "floor_stone", "moonless", "黑曜哨所", 12, 12, 14, 13, 1.0, 3.8, "S", "E")
		addBuildingRoom(&obs, &scenery, prefix+"_bunk_se", "moonless_wall", "floor_stone", "moonless", "黑曜禁库", 64, 65, 14, 13, 1.0, 3.8, "N", "W")
		chestPts = append(chestPts, config.Vec2{X: 19, Y: 18.5}, config.Vec2{X: 71, Y: 71.5})

		addCover("pil_ne1", "pillar", "moonless_wall", 66, 18, 3.4, 3.4)
		addCover("pil_ne2", "cover", "moonless_wall", 73, 25, 3.2, 2.8)
		addCover("pil_sw1", "pillar", "moonless_wall", 18, 66, 3.4, 3.4)
		addCover("pil_sw2", "cover", "moonless_wall", 25, 73, 3.2, 2.8)
		chestPts = append(chestPts, config.Vec2{X: 68, Y: 24})

		// Keep m0_bush_n exactly at (42, 12, 6, 4.5) for stealth tests
		addBush("bush_n", 42, 12, 6, 4.5)
		addBush("bush_s", 42, 73.5, 6, 4.5)
		addBush("bush_w", 12, 42.75, 4.5, 6)
		addBush("bush_e", 73.5, 42.75, 4.5, 6)
		addBush("bush_ne", 58, 16, 4.8, 4.4)
		addBush("bush_sw", 27, 68, 4.8, 4.4)
	}

	if rot != 0 {
		for i := range obs {
			obs[i].X, obs[i].Y, obs[i].W, obs[i].H = rotateRectAboutCenter(obs[i].X, obs[i].Y, obs[i].W, obs[i].H, rot)
		}
		for i := range bushes {
			bushes[i].X, bushes[i].Y, bushes[i].W, bushes[i].H = rotateRectAboutCenter(bushes[i].X, bushes[i].Y, bushes[i].W, bushes[i].H, rot)
		}
		for i := range scenery {
			scenery[i].X, scenery[i].Y, scenery[i].W, scenery[i].H = rotateRectAboutCenter(scenery[i].X, scenery[i].Y, scenery[i].W, scenery[i].H, rot)
		}
		for i := range chestPts {
			chestPts[i].X, chestPts[i].Y = rotatePointAboutCenter(chestPts[i].X, chestPts[i].Y, rot)
		}
	}

	var safeChests []config.Vec2
	for _, pt := range chestPts {
		if pointClearOfObstaclesList(obs, pt.X, pt.Y, 1.4) {
			safeChests = append(safeChests, pt)
		}
	}

	return config.MapSpatial{
		Width:       MapSize,
		Height:      MapSize,
		ChestPoints: safeChests,
		Obstacles:   obs,
		Bushes:      bushes,
		Scenery:     scenery,
	}
}
