package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// ItemSpec is the unified strongly-typed item model shared across maps, NPCs,
// recipes, shops, loot pools, special crafting, and runtime inventory slots.
// When loaded from a catalog reference (`templateId != ""`), TemplateID stays
// immutable even across runtime renames, poison conversions, or `+改` mods.
// Stack == -1 represents infinite durability/uses (legacy "∞").
type ItemSpec struct {
	WeaponClass string       `json:"weaponClass,omitempty"`
	Barrage     *BarrageSpec `json:"barrage,omitempty"`
	TemplateID string      `json:"templateId,omitempty"`
	OriginName string      `json:"originName,omitempty"`
	EnhanceLv  int         `json:"enhanceLv,omitempty"`
	ItemID     string      `json:"itemId,omitempty"`
	Name       string      `json:"name"`
	Kind       string      `json:"kind"`
	Effect     int         `json:"effect"`
	Stack      int         `json:"stack"`
	Flags      []string    `json:"flags,omitempty"`
	Meta       string      `json:"meta,omitempty"`
	FlagsMask  uint64      `json:"-"`
	BehaviorID string      `json:"-"`
	Params     *ItemParams `json:"-"`

	// Explicit field presence bits set during JSON unmarshaling of catalog refs.
	hasName   bool
	hasKind   bool
	hasEffect bool
	hasStack  bool
	hasFlags  bool
	hasMeta   bool
}

// UnmarshalJSON tracks which override fields were explicitly specified alongside a templateId reference
// (preserving explicit 0 or empty slice overrides vs omitted defaults).
func (it *ItemSpec) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*it = ItemSpec{}
		return nil
	}
	type rawItemSpec struct {
		TemplateID string    `json:"templateId,omitempty"`
		OriginName string    `json:"originName,omitempty"`
		EnhanceLv  int       `json:"enhanceLv,omitempty"`
		ItemID     string    `json:"itemId,omitempty"`
		Name       *string   `json:"name,omitempty"`
		Kind       *string   `json:"kind,omitempty"`
		Effect     *int      `json:"effect,omitempty"`
		Stack      *int      `json:"stack,omitempty"`
		Flags      *[]string `json:"flags,omitempty"`
		Meta       *string   `json:"meta,omitempty"`
	}
	var raw rawItemSpec
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*it = ItemSpec{
		TemplateID: raw.TemplateID,
		OriginName: raw.OriginName,
		EnhanceLv:  raw.EnhanceLv,
		ItemID:     raw.ItemID,
	}
	if raw.Name != nil {
		it.Name = *raw.Name
		it.hasName = true
	}
	if raw.Kind != nil {
		it.Kind = *raw.Kind
		it.hasKind = true
	}
	if raw.Effect != nil {
		it.Effect = *raw.Effect
		it.hasEffect = true
	}
	if raw.Stack != nil {
		it.Stack = *raw.Stack
		it.hasStack = true
	}
	if raw.Flags != nil {
		it.Flags = append([]string(nil), (*raw.Flags)...)
		it.hasFlags = true
	}
	if raw.Meta != nil {
		it.Meta = *raw.Meta
		it.hasMeta = true
	}
	return nil
}

// Clone returns a deep copy of ItemSpec with an isolated Flags slice and Params struct.
func (it ItemSpec) Clone() ItemSpec {
	if len(it.Flags) > 0 {
		it.Flags = append([]string(nil), it.Flags...)
	} else if it.Flags != nil {
		it.Flags = []string{}
	}
	it.Params = it.Params.Clone()
	it.Barrage = it.Barrage.Clone()
	return it
}

// ClonePtr returns a deep-cloned heap pointer, or nil if it is nil.
func (it *ItemSpec) ClonePtr() *ItemSpec {
	if it == nil {
		return nil
	}
	cp := it.Clone()
	return &cp
}

// EffectiveOriginName returns the pre-mutation catalog name when recorded, otherwise Name.
func (it *ItemSpec) EffectiveOriginName() string {
	if strings.TrimSpace(it.OriginName) != "" {
		return strings.TrimSpace(it.OriginName)
	}
	return strings.TrimSpace(it.Name)
}

// IsFruitItem reports whether the item carries fruit/peel metadata or flags ('🍎').
func (it *ItemSpec) IsFruitItem() bool {
	if it == nil || strings.TrimSpace(it.Name) == "" {
		return false
	}
	if it.Params != nil && it.Params.IsFruit {
		return true
	}
	if strings.TrimSpace(it.Meta) == "🍎" {
		return true
	}
	return hasStringToken(it.Flags, "🍎")
}

// DefaultWeaponClass returns the canonical fallback weaponClass for a weapon kind.
func DefaultWeaponClass(kind string) string {
	k := strings.TrimSpace(kind)
	if !strings.HasPrefix(k, "W") {
		return ""
	}
	switch {
	case k == "WN":
		return "wn_unarmed"
	case k == "WJ":
		return "wj_heavy"
	case k == "WB":
		return "wb_default"
	case k == "WD":
		return "wd_mine"
	case k == "WP":
		return "wp_default"
	case k == "WK":
		return "wk_default"
	case k == "WG":
		return "wg_semi"
	case k == "WC":
		return "wc_flat"
	case k == "WF":
		return "wf_default"
	case len(k) == 4 && strings.HasPrefix(k, "WK") && k[2] >= '0' && k[2] <= '9' && k[3] >= '0' && k[3] <= '9':
		return "wk_default"
	case len(k) == 4 && strings.HasPrefix(k, "WC") && k[2] >= '0' && k[2] <= '9' && k[3] >= '0' && k[3] <= '9':
		return "wc_flat"
	case len(k) == 3:
		return "w_compound"
	default:
		return "w_compound"
	}
}

// Compile recursively builds FlagsMask from Flags and binds canonical BehaviorID / ItemID / Params.
// When TemplateID is already bound, ItemID remains pinned to TemplateID across runtime mutations.
func (it *ItemSpec) Compile() error {
	if it.WeaponClass == "" && strings.HasPrefix(it.Kind, "W") {
		it.WeaponClass = DefaultWeaponClass(it.Kind)
	}
	meta := ResolveItemBehavior(it)
	if it.TemplateID != "" {
		if it.ItemID == "" {
			it.ItemID = it.TemplateID
		}
		if it.OriginName == "" {
			it.OriginName = it.Name
		}
		// Update BehaviorID only if unset or if Kind mutated into a poison food / deployed trap.
		if it.BehaviorID == "" || meta.BehaviorID == BehaviorPoisonFood || meta.BehaviorID == BehaviorUtilTrapDeploy {
			it.BehaviorID = meta.BehaviorID
		}
	} else {
		it.BehaviorID = meta.BehaviorID
		if it.ItemID == "" {
			it.ItemID = meta.DefaultItemID
		}
	}
	it.Params = MergeDerivedItemParams(it.Params, DeriveItemParams(it.Name, it.Kind, it.Meta, it.Flags, meta))
	if len(it.Flags) == 0 {
		it.FlagsMask = 0
		return nil
	}
	mask, err := CompileFlags(it.Flags)
	it.FlagsMask = mask
	return err
}

// BarrageSpec parameterizes multi-pattern WF spellcard barrages defined on weapon templates.
type BarrageSpec struct {
	Preset          string   `json:"preset"`
	SubPattern      string   `json:"subPattern,omitempty"`
	Shape           string   `json:"shape,omitempty"`
	Colors          []string `json:"colors,omitempty"`
	CycleColors     []string `json:"cycleColors,omitempty"`
	Count           int      `json:"count,omitempty"`
	SpreadDeg       float64  `json:"spreadDeg,omitempty"`
	SpeedMps        float64  `json:"speedMps,omitempty"`
	RangeM          float64  `json:"rangeM,omitempty"`
	RadiusM         float64  `json:"radiusM,omitempty"`
	BeamWidthM      float64  `json:"beamWidthM,omitempty"`
	BlastRadiusM    float64  `json:"blastRadiusM,omitempty"`
	DelaySec        float64  `json:"delaySec,omitempty"`
	StaggerDelaySec float64  `json:"staggerDelaySec,omitempty"`
	SpeedCurve      string   `json:"speedCurve,omitempty"`
	OrbitVisual     string   `json:"orbitVisual,omitempty"`
	ScaleWithBurst  bool     `json:"scaleWithBurst,omitempty"`
}

// Clone returns an isolated deep copy of BarrageSpec.
func (b *BarrageSpec) Clone() *BarrageSpec {
	if b == nil {
		return nil
	}
	cp := *b
	if len(b.Colors) > 0 {
		cp.Colors = append([]string(nil), b.Colors...)
	}
	if len(b.CycleColors) > 0 {
		cp.CycleColors = append([]string(nil), b.CycleColors...)
	}
	return &cp
}

// --- Maps ---

type MapIndex struct {
	Version string                    `json:"version"`
	MapSize float64                   `json:"mapSizeMeters"`
	MapIDs  []int                     `json:"mapIds"`
	Summary map[int]MapSummaryEntry   `json:"summary"`
}

type MapSummaryEntry struct {
	Name     string `json:"name"`
	Branches int    `json:"branches"`
	Tag      string `json:"tag,omitempty"`
}

type MapDef struct {
	ID       int         `json:"id"`
	Name     string      `json:"name"`
	Tag      string      `json:"tag,omitempty"`
	Branches []MapBranch `json:"branches"`
}

type MapBranch struct {
	BranchID    int            `json:"branchId"`
	Name        string         `json:"name"`
	GridCoord   string         `json:"gridCoord,omitempty"`
	Description string         `json:"description,omitempty"`
	BG          string         `json:"bg,omitempty"`
	Events      []string       `json:"events,omitempty"`
	IsIndoor    bool           `json:"isIndoor"`
	Flags       []string       `json:"flags,omitempty"`
	Tag         string         `json:"tag,omitempty"`
	ItemSpawns  []MapItemSpawn `json:"itemSpawns,omitempty"`
	NPCSpawns   map[int]int    `json:"npcSpawns,omitempty"`
	Spatial     MapSpatial     `json:"spatial"`
}

type MapItemSpawn struct {
	AreaStage int      `json:"areaStage"`
	Count     int      `json:"count"`
	SpawnTier string   `json:"spawnTier"` // "ground" | "chest" | "large_chest" | "small_chest" | "ground_forced"
	Item      ItemSpec `json:"item"`
}

type Vec2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type RectObstacle struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"` // "wall" | "cover" | "pillar" | "tree" | "fountain" | "bush"
	Style string  `json:"style,omitempty"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

type SceneryProp struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"` // "road" | "plaza" | "floor_wood" | "floor_tile" | "floor_metal" | "floor_stone" | "floor_shrine" | "water_pond" | "flower_bed" | "torii_gate" | "runic_circle" | "helipad" | "snow_plaza" | "ruin_pad"
	Style string  `json:"style,omitempty"`
	Label string  `json:"label,omitempty"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

type Landmark struct {
	Name string  `json:"name"`
	Kind string  `json:"kind"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type MapSpatial struct {
	Width       float64        `json:"width"`
	Height      float64        `json:"height"`
	Landmarks   []Landmark     `json:"landmarks,omitempty"`
	ChestPoints []Vec2         `json:"chestPoints,omitempty"`
	Obstacles   []RectObstacle `json:"obstacles,omitempty"`
	Bushes      []RectObstacle `json:"bushes,omitempty"`
	Scenery     []SceneryProp  `json:"scenery,omitempty"`
}

// --- NPCs ---

type NpcCatalog struct {
	Version   string                    `json:"version"`
	NPCs      []NpcDef                  `json:"npcs"`
	EvolveMap map[int]map[string]string `json:"evolveMap,omitempty"`
}

type NpcDef struct {
	ID            int               `json:"id"`
	TypeID        int               `json:"typeId"`
	Name          string            `json:"name"`
	Gender        string            `json:"gender,omitempty"`
	Avatar        int               `json:"avatar"`
	Club          int               `json:"club"`
	Stats         NpcStats          `json:"stats"`
	Proficiencies NpcProficiencies  `json:"proficiencies"`
	AIProfile     NpcAIProfile      `json:"aiProfile"`
	Equipment     NpcEquipment      `json:"equipment"`
	Inventory     []ItemSpec        `json:"inventory,omitempty"`
	Drops         []ItemSpec        `json:"drops,omitempty"`
	ClubSkills    map[string]any    `json:"clubSkills,omitempty"`
	EvolveTo      string            `json:"evolveTo,omitempty"`
	Probability   float64           `json:"probability,omitempty"`
}

type NpcStats struct {
	HP      int    `json:"hp"`
	MaxHP   int    `json:"maxHp"`
	MaxSP   int    `json:"maxSp"`
	Att     int    `json:"att"`
	Def     int    `json:"def"`
	Level   int    `json:"level"`
	Skill   int    `json:"skill"`
	Money   int    `json:"money"`
	Rage    int    `json:"rage"`
	RP      int    `json:"rp"`
	Inf     string `json:"inf,omitempty"`
	Horizon int    `json:"horizon,omitempty"`
}

type NpcProficiencies struct {
	WP int `json:"wp"`
	WK int `json:"wk"`
	WC int `json:"wc"`
	WG int `json:"wg"`
	WD int `json:"wd"`
	WF int `json:"wf"`
}

type NpcAIProfile struct {
	Tier        string `json:"tier"` // "boss" | "artisan" | "hologram" | "minion" | "special"
	Pose        int    `json:"pose"`
	Tactic      int    `json:"tactic"`
	Mode        int    `json:"mode"`
	HelpCount   int    `json:"helpCount,omitempty"`
	Description string `json:"description,omitempty"`
}

type NpcEquipment struct {
	Weapon    *ItemSpec `json:"weapon,omitempty"`
	Body      *ItemSpec `json:"body,omitempty"`
	Head      *ItemSpec `json:"head,omitempty"`
	Arm       *ItemSpec `json:"arm,omitempty"`
	Foot      *ItemSpec `json:"foot,omitempty"`
	Accessory *ItemSpec `json:"accessory,omitempty"`
}

// --- Spawn Rules ---

type SpawnRules struct {
	Version         string                     `json:"version"`
	GameMapsMode    *GameMapsMode              `json:"gameMapsMode,omitempty"`
	Rules           []NpcSpawnRule             `json:"rules"`
	SubMapOverrides map[int]map[string][]int   `json:"subMapOverrides,omitempty"`
}

type GameMapsMode struct {
	Entry   int            `json:"entry"`
	Pick    map[string]int `json:"pick"`
	Exclude []int          `json:"exclude,omitempty"`
}

type NpcSpawnRule struct {
	TypeID     int      `json:"typeId"`
	SpawnStage string   `json:"spawnStage"` // "init" | "add"
	Num        int      `json:"num"`
	TargetMode string   `json:"targetMode"` // "any" | "map_ids" | "map_name"
	MapIDs     []int    `json:"mapIds,omitempty"`
	MapName    string   `json:"mapName,omitempty"`
	Exclude    []string `json:"exclude,omitempty"`
}

// --- Recipes, Shops, Loot Pools, Special Craft, Sets, Audio ---

type RecipesCatalog struct {
	Version string       `json:"version"`
	Recipes []RecipeDef  `json:"recipes"`
}

type RecipeDef struct {
	Class  string   `json:"class"`
	Stuff  []string `json:"stuff"`
	Result ItemSpec `json:"result"`
	Karma1 any      `json:"karma1,omitempty"`
	Karma2 any      `json:"karma2,omitempty"`
}

type ShopCatalog struct {
	Version    string         `json:"version"`
	Categories []ShopCategory `json:"categories"`
	Items      []ShopItem     `json:"items"`
}

type ShopCategory struct {
	Kind int    `json:"kind"`
	Name string `json:"name"`
}

type ShopItem struct {
	Kind  int      `json:"kind"`
	Num   int      `json:"num"`
	Price int      `json:"price"`
	Area  int      `json:"area"`
	Item  ItemSpec `json:"item"`
}

type LootPoolsCatalog struct {
	Version      string                `json:"version"`
	ActivePhase1 []string              `json:"activePhase1"`
	FlatPools    map[string][]ItemSpec `json:"flatPools"`
	TieredPools  map[string]TieredPool `json:"tieredPools"`
}

type TieredPool struct {
	Note  string                `json:"note,omitempty"`
	Rolls []any                 `json:"rolls,omitempty"`
	Tiers map[string][]ItemSpec `json:"tiers"`
}

type SpecialCraftCatalog struct {
	Version   string            `json:"version"`
	Synchro   []SynchroRecipe   `json:"synchro"`
	Overlay   []OverlayRecipe   `json:"overlay"`
	WepChange []WepChangeRecipe `json:"wepchange"`
}

type SynchroRecipe struct {
	Result       ItemSpec `json:"result"`
	Star         int      `json:"star"`
	ReqTuner     string   `json:"reqTuner,omitempty"`
	ReqMaterials []string `json:"reqMaterials,omitempty"`
}

type OverlayRecipe struct {
	Result        ItemSpec `json:"result"`
	Star          int      `json:"star"`
	MaterialCount int      `json:"materialCount"`
}

type WepChangeRecipe struct {
	FromTemplateID string   `json:"fromTemplateId,omitempty"`
	From           string   `json:"from,omitempty"`
	Result         ItemSpec `json:"result"`
	Reversible     bool     `json:"reversible"`
}

type SetItemsCatalog struct {
	Version string                       `json:"version"`
	Info    map[string]SetInfo           `json:"setItemsInfo"`
	Slots   map[string]map[string]string `json:"setItems"`
}

type SetInfo struct {
	Name   string `json:"name"`
	Active []int  `json:"active"`
}

type AudioCatalog struct {
	Version       string              `json:"version"`
	DefaultVolume int                 `json:"defaultVolume"`
	EventBGM      map[string][]string `json:"eventBgm"`
	PlsBGM        map[string][]string `json:"plsBgm"`
	PAreaBGM      []any               `json:"pareaBgm,omitempty"`
	RegularBGM    []string            `json:"regularBgm"`
	BGMBook       map[string][]int    `json:"bgmBook"`
	BGMList       []AudioTrack        `json:"bgmList"`
}

type AudioTrack struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Type string `json:"type"`
}

// --- Combat Math + Realtime 2D Action / Club / Item Configs ---

type CombatMath struct {
	Version               string               `json:"version"`
	CounterObbs           map[string]int       `json:"counterObbs"`
	RangeInfo             map[string]int       `json:"rangeInfo"`
	HitrateObbs           map[string]int       `json:"hitrateObbs"`
	HitrateMaxObbs        map[string]int       `json:"hitrateMaxObbs"`
	HitrateR              map[string]float64   `json:"hitrateR"`
	DmgFluc               map[string]int       `json:"dmgFluc"`
	SkillDmg              map[string]float64   `json:"skillDmg"`
	DefKind               map[string]string    `json:"defKind"`
	WeatherAttackModifier []int                `json:"weatherAttackModifier"`
	WeatherDefendModifier []int                `json:"weatherDefendModifier"`
	WeatherFindR          []int                `json:"weatherFindR"`
	WeatherHideR          []int                `json:"weatherHideR"`
	WeatherActiveR        []int                `json:"weatherActiveR"`
	PoseAttackModifier    []int                `json:"poseAttackModifier"`
	PoseDefendModifier    []int                `json:"poseDefendModifier"`
	PoseFindModifier      []int                `json:"poseFindModifier"`
	PoseHideModifier      []int                `json:"poseHideModifier"`
	PoseActiveModifier    []int                `json:"poseActiveModifier"`
	PoseCounterModifier   []int                `json:"poseCounterModifier"`
	TacticAttackModifier  []int                `json:"tacticAttackModifier"`
	TacticDefendModifier  []int                `json:"tacticDefendModifier"`
	TacticHideModifier    []int                `json:"tacticHideModifier"`
	PlsAttackModifier     []int                `json:"plsAttackModifier"`
	PlsDefendModifier     []int                `json:"plsDefendModifier"`
	PlsFindModifier       []int                `json:"plsFindModifier"`
	PlsHideModifier       []int                `json:"plsHideModifier"`
	ExAttack              []string             `json:"exAttack"`
	ExDefKind             map[string]string    `json:"exDefKind"`
	ExGoodWep             map[string]string    `json:"exGoodWep"`
	ExDmgDef              map[string]string    `json:"exDmgDef"`
	ExBaseDmg             map[string]int       `json:"exBaseDmg"`
	ExMaxDmg              map[string]int       `json:"exMaxDmg"`
	ExWepDmg              map[string]int       `json:"exWepDmg"`
	ExSkillDmg            map[string]int       `json:"exSkillDmg"`
	ExDmgFluc             map[string]int       `json:"exDmgFluc"`
	ExInf                 map[string]string    `json:"exInf"`
	ExInfPunish           map[string]float64   `json:"exInfPunish"`
	ExInfR                map[string]int       `json:"exInfR"`
	ExMaxInfR             map[string]int       `json:"exMaxInfR"`
	ExSkillInfR           map[string]float64   `json:"exSkillInfR"`
	InfAttP               map[string]float64   `json:"infAttP"`
	InfDefP               map[string]float64   `json:"infDefP"`
	InfHtrP               map[string]float64   `json:"infHtrP"`
	InfActiveP            map[string]float64   `json:"infActiveP"`
	InfCounterP           map[string]float64   `json:"infCounterP"`
	Stances               map[string]StanceCfg `json:"stances"`
}

type StanceCfg struct {
	ID              string  `json:"id"`
	Label           string  `json:"label"`
	MoveSpeedMult   float64 `json:"moveSpeedMult"`
	EnemyVisionM    float64 `json:"enemyVisionM"`
	ItemSenseM      float64 `json:"itemSenseM"`
	AttackMult      float64 `json:"attackMult"`
	DefenseMult     float64 `json:"defenseMult"`
	PassiveRegenSec float64 `json:"passiveRegenSec,omitempty"`
}

type WeaponActionsCatalog struct {
	Version  string                       `json:"version"`
	Profiles map[string]WeaponActionSpec  `json:"profiles"`
}

type WeaponActionSpec struct {
	WeaponClass      string  `json:"weaponClass,omitempty"`
	Delivery         string  `json:"delivery,omitempty"`
	ChargeMaxSec     float64 `json:"chargeMaxSec,omitempty"`
	MinDmgMult       float64 `json:"minDmgMult,omitempty"`
	MaxDmgMult       float64 `json:"maxDmgMult,omitempty"`
	MinRangeRatio    float64 `json:"minRangeRatio,omitempty"`
	MinWidthRatio    float64 `json:"minWidthRatio,omitempty"`
	DashDistM        float64 `json:"dashDistM,omitempty"`
	DeadzoneRatio    float64 `json:"deadzoneRatio,omitempty"`
	ChaseBuffSec     float64 `json:"chaseBuffSec,omitempty"`
	ChaseBuffMult    float64 `json:"chaseBuffMult,omitempty"`
	BurstByDefault   bool    `json:"burstByDefault,omitempty"`
	BurstIntervalSec float64 `json:"burstIntervalSec,omitempty"`
	PelletsMin       int     `json:"pelletsMin,omitempty"`
	PelletsMax       int     `json:"pelletsMax,omitempty"`
	SpreadDeg        float64 `json:"spreadDeg,omitempty"`
	NoPierce         bool    `json:"noPierce,omitempty"`
	ReverseAim       bool    `json:"reverseAim,omitempty"`
	LobScale         float64 `json:"lobScale,omitempty"`
	MoveSpeedAdd     float64 `json:"moveSpeedAdd,omitempty"`
	MoveSpeedMult    float64 `json:"moveSpeedMult,omitempty"`
	VulnMult         float64 `json:"vulnMult,omitempty"`
	ScopeFogRadiusM  float64 `json:"scopeFogRadiusM,omitempty"`
	Kind           string  `json:"kind"`
	Name           string  `json:"name"`
	Category       string  `json:"category"` // "melee" | "wave" | "lob" | "projectile" | "hitscan" | "trap"
	RangeM         float64 `json:"rangeM"`
	WidthM         float64 `json:"widthM,omitempty"`
	ArcDeg         float64 `json:"arcDeg,omitempty"`
	WindupSec      float64 `json:"windupSec"`
	ActiveSec      float64 `json:"activeSec"`
	RecoverySec    float64 `json:"recoverySec"`
	ComboSteps     int     `json:"comboSteps,omitempty"`
	ComboWindowSec float64 `json:"comboWindowSec,omitempty"`
	ProjectileMps  float64 `json:"projectileMps,omitempty"`
	HomingDegPerS  float64 `json:"homingDegPerSec,omitempty"`
	MagazineSize   int     `json:"magazineSize,omitempty"`
	ReloadSec      float64 `json:"reloadSec,omitempty"`
	FuseDelaySec   float64 `json:"fuseDelaySec,omitempty"`
	BlastRadiusM   float64 `json:"blastRadiusM,omitempty"`
	BaseMaxMines   int     `json:"baseMaxMines,omitempty"`
	StaminaCost    int     `json:"staminaCost"`
}

type ClubsBase6Catalog struct {
	Version          string             `json:"version"`
	BaseMoveSpeedMps float64            `json:"baseMoveSpeedMps"`
	MapSizeMeters    float64            `json:"mapSizeMeters"`
	UniversalSkills  []UniversalSkill   `json:"universalSkills"`
	Counters         map[string]string  `json:"counters"`
	Clubs            []ClubSpec         `json:"clubs"`
}

type UniversalSkill struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MaxLevel    int    `json:"maxLevel"`
}

type ClubTreeSkill struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Kind          string   `json:"kind"` // "passive" | "battle" | "active" | "switch"
	SlotKey       string   `json:"slotKey,omitempty"`
	UnlockLevel   int      `json:"unlockLevel,omitempty"`
	MaxLevel      int      `json:"maxLevel,omitempty"`
	Costs         []int    `json:"costs,omitempty"`
	RageCost      int      `json:"rageCost,omitempty"`
	CooldownSec   float64  `json:"cooldownSec,omitempty"`
	MaxUses       int      `json:"maxUses,omitempty"`
	MutexWith     string   `json:"mutexWith,omitempty"`
	PrereqDesc    string   `json:"prereqDesc,omitempty"`
	SwitchChoices []string `json:"switchChoices,omitempty"`
}

type ClubSpec struct {
	ID               int              `json:"id"`
	Name             string           `json:"name"`
	PrimaryWeaponKey string           `json:"primaryWeaponKey"`
	CountersTarget   string           `json:"countersTarget,omitempty"`
	Mobility         ClubMobilitySpec `json:"mobility"`
	Passive          ClubSkillSpec    `json:"passive"`
	Active           ClubSkillSpec    `json:"active"`
	SkillTree        []ClubTreeSkill  `json:"skillTree,omitempty"`
}

type ClubMobilitySpec struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	Type                string  `json:"type"` // "dash" | "charge" | "phase_float" | "sprint" | "roll" | "stealth_camouflage"
	TalentScalable      bool    `json:"talentScalable"`
	DistanceM           float64 `json:"distanceM,omitempty"`
	SpeedMps            float64 `json:"speedMps,omitempty"`
	AccelSec            float64 `json:"accelSec,omitempty"`
	WindupSec           float64 `json:"windupSec,omitempty"`
	DurationSec         float64 `json:"durationSec,omitempty"`
	StaggerSec          float64 `json:"staggerSec,omitempty"`
	DetectRadiusM       float64 `json:"detectRadiusM,omitempty"`
	SuperArmor          bool    `json:"superArmor,omitempty"`
	Invulnerable        bool    `json:"invulnerable,omitempty"`
	CanEarlyBrake       bool    `json:"canEarlyBrake,omitempty"`
	HoldToSustain       bool    `json:"holdToSustain,omitempty"`
	InterruptedByAction bool    `json:"interruptedByAction,omitempty"`
	InterruptTalentID   string  `json:"interruptTalentId,omitempty"`
	CooldownSec         float64 `json:"cooldownSec"`
	StaminaCost         int     `json:"staminaCost"`
}

type ClubSkillSpec struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	TalentScalable bool    `json:"talentScalable"`
	MaxLevel       int     `json:"maxLevel"`
	CooldownSec    float64 `json:"cooldownSec,omitempty"`
	StaminaCost    int     `json:"staminaCost,omitempty"`
	SmokeRadiusM   float64 `json:"smokeRadiusM,omitempty"`
	SmokeDurSec    float64 `json:"smokeDurationSec,omitempty"`
}

type ItemsBehaviorCatalog struct {
	Version    string                    `json:"version"`
	Rules      map[string]ItemBehavior   `json:"rules"`
}

type ItemBehavior struct {
	Key            string  `json:"key"`
	KindPrefix     string  `json:"kindPrefix"`
	Name           string  `json:"name"`
	ActionMode     string  `json:"actionMode"` // "channel_consume" | "deploy_trap" | "toggle_panel" | "scan_pulse"
	ChannelSec     float64 `json:"channelSec"`
	MoveCancels    bool    `json:"moveCancels"`
	DamageCancels  bool    `json:"damageCancels"`
	EffectSummary  string  `json:"effectSummary"`
}

// --- Loaded GameData Container + Runtime Indexes ---

type GameData struct {
	DataDir         string `json:"-"`
	CatalogLoaded   bool
	Templates       []*ItemTemplate
	TemplatesByID   map[string]*ItemTemplate
	TemplatesByName map[string][]*ItemTemplate
	TemplatesByKey  map[string]*ItemTemplate
	WhereUsed       map[string][]ItemUsageRef
	Health          CatalogHealthReport

	MapIndex       MapIndex
	Maps           []MapDef
	MapsByID       map[int]*MapDef
	NPCs           NpcCatalog
	NPCsByID       map[int]*NpcDef
	SpawnRules     SpawnRules
	Recipes        RecipesCatalog
	Shops          ShopCatalog
	LootPools      LootPoolsCatalog
	SpecialCraft   SpecialCraftCatalog
	SetItems       SetItemsCatalog
	Audio          AudioCatalog
	CombatMath     CombatMath
	Weapons        WeaponActionsCatalog
	Clubs          ClubsBase6Catalog
	ClubsByID      map[int]*ClubSpec
	ClubSkillsByID map[int]map[string]*ClubTreeSkill
	Items          ItemsBehaviorCatalog
}

// NewItem instantiates a deep-cloned runtime ItemSpec from the central catalog by templateId.
func (gd *GameData) NewItem(templateID string) (ItemSpec, bool) {
	if gd == nil || gd.TemplatesByID == nil {
		return ItemSpec{}, false
	}
	tmpl, ok := gd.TemplatesByID[templateID]
	if !ok || tmpl == nil {
		return ItemSpec{}, false
	}
	return tmpl.NewInstance(), true
}

// NewItemOrFallback returns a deep-cloned instance from templateID, falling back safely if missing.
func (gd *GameData) NewItemOrFallback(templateID string, fallback ItemSpec) ItemSpec {
	if it, ok := gd.NewItem(templateID); ok {
		return it
	}
	cp := fallback.Clone()
	_ = cp.Compile()
	return cp
}

// NewItemBySpec resolves a canonical ItemTemplate matching (Name, Kind, Effect, Flags, Meta)
// and instantiates a deep-cloned runtime ItemSpec (overriding Stack only if distinct from template default).
func (gd *GameData) NewItemBySpec(spec ItemSpec) ItemSpec {
	if gd != nil && gd.TemplatesByKey != nil {
		key := CanonicalSpecKey(spec.Name, spec.Kind, spec.Effect, spec.Flags, spec.Meta)
		if tmpl, ok := gd.TemplatesByKey[key]; ok && tmpl != nil {
			inst := tmpl.NewInstance()
			inst.Stack = spec.Stack
			_ = inst.Compile()
			return inst
		}
	}
	cp := spec.Clone()
	_ = cp.Compile()
	return cp
}

// NewUnarmedWeapon returns an isolated unarmed WN weapon instance backed by the catalog when loaded.
func (gd *GameData) NewUnarmedWeapon() *ItemSpec {
	wep := gd.NewItemBySpec(ItemSpec{Name: "空手", Kind: "WN", Effect: 0, Stack: -1})
	return &wep
}

// NewGriefSeed returns an isolated 悲叹之种 instance backed by the catalog when loaded.
func (gd *GameData) NewGriefSeed() ItemSpec {
	return gd.NewItemBySpec(ItemSpec{Name: "悲叹之种", Kind: "X", Effect: 1, Stack: 1})
}

// ResolveItemSpec expands a catalog reference (`templateId` + optional local overrides) into a full compiled ItemSpec
// and records reference provenance into gd.WhereUsed. If `templateId` is empty, falls back to legacy inline Compile().
func (gd *GameData) ResolveItemSpec(it *ItemSpec, source, detail string) error {
	if it == nil {
		return nil
	}
	if it.TemplateID != "" {
		if !gd.CatalogLoaded || gd.TemplatesByID == nil {
			return fmt.Errorf("%s %s references templateId %q, but no item catalog is loaded", source, detail, it.TemplateID)
		}
		tmpl, ok := gd.TemplatesByID[it.TemplateID]
		if !ok || tmpl == nil {
			gd.Health.UnresolvedRefs = append(gd.Health.UnresolvedRefs, fmt.Sprintf("%s (%s): %s", source, detail, it.TemplateID))
			return fmt.Errorf("%s %s references unknown templateId %q", source, detail, it.TemplateID)
		}
		resolved := tmpl.NewInstance()
		if it.hasName {
			resolved.Name = it.Name
		}
		if it.hasKind {
			resolved.Kind = it.Kind
		}
		if it.hasEffect {
			resolved.Effect = it.Effect
		}
		if it.hasStack {
			resolved.Stack = it.Stack
		}
		if it.hasFlags {
			resolved.Flags = append([]string(nil), it.Flags...)
		}
		if it.hasMeta {
			resolved.Meta = it.Meta
		}
		*it = resolved
		if gd.WhereUsed != nil {
			gd.WhereUsed[tmpl.TemplateID] = append(gd.WhereUsed[tmpl.TemplateID], ItemUsageRef{
				Source: source,
				Detail: detail,
			})
		}
		return it.Compile()
	}
	return it.Compile()
}
