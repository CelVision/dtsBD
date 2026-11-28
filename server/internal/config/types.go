package config

// ItemSpec is the unified strongly-typed item model shared across maps, NPCs,
// recipes, shops, loot pools, and special crafting.
// Stack == -1 represents infinite durability/uses (legacy "∞").
type ItemSpec struct {
	ItemID     string   `json:"itemId,omitempty"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Effect     int      `json:"effect"`
	Stack      int      `json:"stack"`
	Flags      []string `json:"flags,omitempty"`
	Meta       string   `json:"meta,omitempty"`
	FlagsMask  uint64   `json:"-"`
	BehaviorID string   `json:"-"`
}

// Compile recursively builds FlagsMask from Flags and binds canonical BehaviorID / ItemID.
func (it *ItemSpec) Compile() error {
	meta := ResolveItemBehavior(it)
	it.BehaviorID = meta.BehaviorID
	if it.ItemID == "" {
		it.ItemID = meta.DefaultItemID
	}
	if len(it.Flags) == 0 {
		it.FlagsMask = 0
		return nil
	}
	mask, err := CompileFlags(it.Flags)
	it.FlagsMask = mask
	return err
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
	SpawnTier string   `json:"spawnTier"` // "ground" | "chest"
	Item      ItemSpec `json:"item"`
}

type Vec2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type RectObstacle struct {
	ID   string  `json:"id"`
	Kind string  `json:"kind"` // "wall" | "cover" | "bush"
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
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
	From   string   `json:"from"`
	Result ItemSpec `json:"result"`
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
	MapIndex     MapIndex
	Maps         []MapDef
	MapsByID     map[int]*MapDef
	NPCs         NpcCatalog
	NPCsByID     map[int]*NpcDef
	SpawnRules   SpawnRules
	Recipes      RecipesCatalog
	Shops        ShopCatalog
	LootPools    LootPoolsCatalog
	SpecialCraft SpecialCraftCatalog
	SetItems     SetItemsCatalog
	Audio        AudioCatalog
	CombatMath   CombatMath
	Weapons      WeaponActionsCatalog
	Clubs        ClubsBase6Catalog
	ClubsByID      map[int]*ClubSpec
	ClubSkillsByID map[int]map[string]*ClubTreeSkill
	Items        ItemsBehaviorCatalog
}
