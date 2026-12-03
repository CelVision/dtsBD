package protocol

import "encoding/json"

// ChannelKind distinguishes the two logical WebSocket communication channels.
type ChannelKind uint8

const (
	ChannelFrame ChannelKind = 1 // 30Hz spatial state / input snapshots
	ChannelEvent ChannelKind = 2 // Event-driven inventory, UI, chat, teleport JSON
)

// Action flags packed inside InputFrame.ActionBit.
const (
	ActionAttack       uint32 = 1 << 0
	ActionActive       uint32 = 1 << 1
	ActionMobilityTap  uint32 = 1 << 2
	ActionHoldMobility uint32 = 1 << 3
	ActionHoldAttack   uint32 = 1 << 4
)

// InputFrame represents one client-predicted movement/action sample at 30Hz.
type InputFrame struct {
	Seq        uint32  `json:"seq"`
	ClientTick uint64  `json:"clientTick,omitempty"`
	MoveX      float64 `json:"moveX"`
	MoveY      float64 `json:"moveY"`
	AimYaw     float64 `json:"aimYaw"`
	AimDistM   float64 `json:"aimDistM"`
	ActionBit  uint32  `json:"actionBit"`
}

// EventEnvelope wraps low-frequency event messages on Channel 2 and WS multiplexing.
type EventEnvelope struct {
	Type    string          `json:"type"`
	Seq     uint64          `json:"seq,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// --- M1/M2.1 30Hz Snapshot DTOs ---

type WorldSnapshot struct {
	Tick            uint64           `json:"tick"`
	RoomMode        string           `json:"roomMode"`
	MapID           int              `json:"mapId"`
	MapName         string           `json:"mapName"`
	Self            ActorView        `json:"self"`
	Actors          []ActorView      `json:"actors"`
	Items           []GroundItemView `json:"items"`
	Traps           []TrapView        `json:"traps,omitempty"`
	RadarMarkers    []RadarMarkerView `json:"radarMarkers,omitempty"`
	Chests          []ChestView      `json:"chests"`
	NearChestID     uint64           `json:"nearChestId,omitempty"`
	Corpses         []CorpseView     `json:"corpses"`
	NearCorpseID    uint64           `json:"nearCorpseId,omitempty"`
	Obstacles          []ObstacleView    `json:"obstacles"`
	Bushes             []ObstacleView    `json:"bushes"`
	Scenery            []SceneryView     `json:"scenery,omitempty"`
	Projectiles        []ProjectileView  `json:"projectiles"`
	Mines           []MineView       `json:"mines"`
	Slashes            []SlashView       `json:"slashes"`
	Smokes             []SmokeView       `json:"smokes"`
	SoundPings         []SoundPingView   `json:"soundPings"`
	CombatFloats       []CombatFloatView `json:"combatFloats,omitempty"`
	Inventory          []BagItemView     `json:"inventory"`
	Teammates          []TeammateView   `json:"teammates,omitempty"`
	Maps               []MapListEntry   `json:"maps"`
	MatchPhase         string           `json:"matchPhase"`
	RestrictStage      int              `json:"restrictStage"`
	MaxRestrictStages  int              `json:"maxRestrictStages"`
	NextRestrictSec    float64          `json:"nextRestrictSec"`
	WeatherID          int              `json:"weatherId"`
	WeatherName        string           `json:"weatherName"`
	BgmBooks           []string         `json:"bgmBooks,omitempty"`
	BgmReason          string           `json:"bgmReason,omitempty"`
	NextRestrictMapIDs []int            `json:"nextRestrictMapIds,omitempty"`
	EndingType         string           `json:"endingType,omitempty"`
	EndingReason       string           `json:"endingReason,omitempty"`
	LastInputSq        uint32           `json:"lastInputSeq"`
	ServerTimeMs       int64            `json:"serverTimeMs,omitempty"`
}

type CorpseView struct {
	ID     uint64        `json:"id"`
	Name   string        `json:"name"`
	Avatar string        `json:"avatar"`
	X      float64       `json:"x"`
	Y      float64       `json:"y"`
	TTL    float64       `json:"ttl"`
	Money  int           `json:"money"`
	Items  []BagItemView `json:"items,omitempty"`
}

type MapListEntry struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Tag         string `json:"tag"`
	Description string `json:"description"`
	IsDeepZone     bool   `json:"isDeepZone"`
	Restricted     bool   `json:"restricted"`
	NextRestricted bool   `json:"nextRestricted,omitempty"`
	IsShop         bool   `json:"isShop"`
	PlayerCount int    `json:"playerCount"`
	NpcCount    int    `json:"npcCount"`
}

type EquipSlotView struct {
	Slot        string   `json:"slot"` // weapon/body/head/arm/foot/accessory
	TemplateID  string   `json:"templateId,omitempty"`
	ItemID      string   `json:"itemId,omitempty"`
	OriginName  string   `json:"originName,omitempty"`
	EnhanceLv   int      `json:"enhanceLv,omitempty"`
	BehaviorID  string   `json:"behaviorId,omitempty"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	Flags       []string `json:"flags,omitempty"`
}

type ActorView struct {
	ID            uint64 `json:"id"`
	Name          string `json:"name"`
	IsBot         bool    `json:"isBot"`
	Tier          string  `json:"tier"` // "player" | "minion" | "hologram" | "artisan" | "boss"
	NpcType       int     `json:"npcType,omitempty"`
	NpcTypeName   string  `json:"npcTypeName,omitempty"`
	Level         int     `json:"level"`
	RadiusM       float64 `json:"radiusM"`
	Avatar        string `json:"avatar"`
	ClubID        int    `json:"clubId"`
	ClubName      string `json:"clubName"`
	ClubWeaponKey string `json:"clubWeaponKey"`
	TeamID        string `json:"teamId,omitempty"`
	WeaponKey     string   `json:"weaponKey"`
	WeaponClass   string   `json:"weaponClass,omitempty"`
	WeaponName    string   `json:"weaponName"`
	WeaponMatched bool     `json:"weaponMatched"`
	OrbitVisual   string   `json:"orbitVisual,omitempty"`
	ScopeFogRadiusM float64 `json:"scopeFogRadiusM,omitempty"`
	WeaponEffect  int      `json:"weaponEffect,omitempty"`
	WeaponStack   int      `json:"weaponStack,omitempty"`
	WeaponFlags   []string `json:"weaponFlags,omitempty"`
	Stance        string `json:"stance"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	AimYaw        float64 `json:"aimYaw"`

	// Authentic qualitative enemy intel (safe for all visible actors).
	HPState   string `json:"hpState"`
	SPState   string `json:"spState"`
	RageState string `json:"rageState"`
	WepeState string `json:"wepeState"`
	Injuries  string `json:"injuries"` // subset of "hbaf"
	Ailments  string `json:"ailments"` // subset of "puiew"

	// Numeric details strictly populated ONLY on Self (0/empty on Actors to prevent leaks).
	HP             int             `json:"hp"`
	MaxHP          int             `json:"maxHp"`
	SP             int             `json:"sp"`
	MaxSP          int             `json:"maxSp"`
	Att            int             `json:"att,omitempty"`
	Def            int             `json:"def,omitempty"`
	BaseAtt        int             `json:"baseAtt,omitempty"`
	BaseDef        int             `json:"baseDef,omitempty"`
	SS             int             `json:"ss"`
	MaxSS          int             `json:"maxSs"`
	SingCD         float64         `json:"singCd,omitempty"`
	RP             int             `json:"rp,omitempty"`
	Exp            int             `json:"exp,omitempty"`
	ExpNext        int             `json:"expNext,omitempty"`
	Rage           int             `json:"rage,omitempty"`
	Money          int             `json:"money,omitempty"`
	SkillPoints    int             `json:"skillPoints,omitempty"`
	Hacked         bool            `json:"hacked,omitempty"`
	Proficiencies  map[string]int  `json:"proficiencies,omitempty"`
	Equipment      []EquipSlotView `json:"equipment,omitempty"`
	SkillLevels    map[string]int     `json:"skillLevels,omitempty"`
	ArmedSkillID   string             `json:"armedSkillId,omitempty"`
	SkillCDs       map[string]float64 `json:"skillCds,omitempty"`
	SkillUses      map[string]int     `json:"skillUses,omitempty"`
	SkillChoices   map[string]string  `json:"skillChoices,omitempty"`
	EnchantStacks  map[string]int     `json:"enchantStacks,omitempty"`
	BuffTimers     map[string]float64 `json:"buffTimers,omitempty"`
	InShopMap      bool            `json:"inShopMap,omitempty"`
	TeleportPhase  string          `json:"teleportPhase,omitempty"` // "" | "casting" | "transition" | "materializing" | "ghost"
	TeleportLeft   float64         `json:"teleportLeft,omitempty"`
	TeleportTarget string          `json:"teleportTarget,omitempty"`
	ChannelKind    string          `json:"channelKind,omitempty"`
	ChannelLabel   string          `json:"channelLabel,omitempty"`
	ChannelPct     float64         `json:"channelPct,omitempty"`
	ChannelLeft    float64         `json:"channelLeft,omitempty"`
	ChannelCanMove bool            `json:"channelCanMove,omitempty"`
	RecoilFXKind   string          `json:"recoilFxKind,omitempty"` // "recoil_heavy" | "recoil_light"
	RecoilFXLeft   float64         `json:"recoilFxLeft,omitempty"`
	FireSlowLeft   float64         `json:"fireSlowLeft,omitempty"`
	GunSpreadDeg   float64         `json:"gunSpreadDeg,omitempty"`
	GunMaxSpreadDeg float64        `json:"gunMaxSpreadDeg,omitempty"`
	GunButtReady   bool            `json:"gunButtReady,omitempty"`

	MagAmmo           int     `json:"magAmmo"`
	MagMax            int     `json:"magMax"`
	ReloadLeft        float64 `json:"reloadLeft"`
	Unreloadable      bool    `json:"unreloadable,omitempty"`
	RequiredAmmoKind  string  `json:"requiredAmmoKind,omitempty"`
	RequiredAmmoLabel string  `json:"requiredAmmoLabel,omitempty"`
	MobilityCD     float64 `json:"mobilityCd"`
	ActiveCD       float64 `json:"activeCd"`
	EnemyVisionM   float64 `json:"enemyVisionM"`
	ItemSenseM     float64 `json:"itemSenseM"`
	SectorBonusM      float64 `json:"sectorBonusM"`
	SectorHalfDeg     float64 `json:"sectorHalfDeg"`
	DetectRadiusM     float64 `json:"detectRadiusM"`
	TrapDetectRadiusM float64 `json:"trapDetectRadiusM"`
	SuperArmor        bool    `json:"superArmor"`
	Invulnerable      bool    `json:"invulnerable"`
	Stealth           bool    `json:"stealth"`
	BushRevealed      bool    `json:"bushRevealed,omitempty"`
	Sprinting         bool    `json:"sprinting"`
	Dashing           bool    `json:"dashing,omitempty"`
	Rolling           bool    `json:"rolling,omitempty"`
	Charging          bool    `json:"charging,omitempty"`
	PhaseWindupPct    float64 `json:"phaseWindupPct,omitempty"`
	PhaseLeft         float64 `json:"phaseLeft,omitempty"`
	SpeedMps          float64 `json:"speedMps"`
	Deflecting     bool    `json:"deflecting"`
	Staggered      bool    `json:"staggered"`
	Stunned         bool    `json:"stunned"`
	Slowed          bool    `json:"slowed"`
	ShieldFlashLeft float64 `json:"shieldFlashLeft,omitempty"`
	UnbrokenTalent  bool    `json:"unbrokenTalent"`
	AimingThrow     bool    `json:"aimingThrow,omitempty"`
	AimDistM        float64 `json:"aimDistM,omitempty"`
	AttackCharging  bool    `json:"attackCharging,omitempty"`
	AttackChargePct float64 `json:"attackChargePct,omitempty"`
	BrickChaseLeft  float64 `json:"brickChaseLeft,omitempty"`
	ArmedMines      int     `json:"armedMines"`
	PendingMines   int     `json:"pendingMines"`
	MaxMines       int     `json:"maxMines"`
	Kills          int     `json:"kills"`
	Alive          bool    `json:"alive"`
	Disconnected   bool    `json:"disconnected,omitempty"`
}

type GroundItemView struct {
	ID          uint64   `json:"id"`
	TemplateID  string   `json:"templateId,omitempty"`
	ItemID      string   `json:"itemId,omitempty"`
	OriginName  string   `json:"originName,omitempty"`
	EnhanceLv   int      `json:"enhanceLv,omitempty"`
	BehaviorID  string   `json:"behaviorId,omitempty"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	Flags       []string `json:"flags,omitempty"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	Tier        string   `json:"tier"`
}

type TrapView struct {
	ID              uint64  `json:"id"`
	OwnerID         uint64  `json:"ownerId"`
	Name            string  `json:"name"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	RadiusM         float64 `json:"radiusM"`
	DiscoverRadiusM float64 `json:"discoverRadiusM"`
	IsNatural       bool    `json:"isNatural"`
}

type RadarMarkerView struct {
	ID      uint64  `json:"id"`
	Name    string  `json:"name"`
	Kind    string  `json:"kind"` // "player" | "npc" | "boss"
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	MapID   int     `json:"mapId"`
	MapName string  `json:"mapName"`
	IsBoss  bool    `json:"isBoss,omitempty"`
}

type ChestView struct {
	ID        uint64        `json:"id"`
	Tier      string        `json:"tier"` // "large" | "small"
	X         float64       `json:"x"`
	Y         float64       `json:"y"`
	Opened    bool          `json:"opened"`
	ItemCount int           `json:"itemCount"`
	Items     []BagItemView `json:"items,omitempty"`
}

type ObstacleView struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind,omitempty"`
	Style string  `json:"style,omitempty"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

type SceneryView struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"`
	Style string  `json:"style,omitempty"`
	Label string  `json:"label,omitempty"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

type ProjectileView struct {
	ID          uint64   `json:"id"`
	OwnerID     uint64   `json:"ownerId"`
	Kind        string   `json:"kind"` // "bullet" | "talisman" | "thrown" | "shotgun" | "gas" | "cannon" | "wf_orb"
	SubPattern  string   `json:"subPattern,omitempty"`
	Shape       string   `json:"shape,omitempty"`
	Color       string   `json:"color,omitempty"`
	Colors      []string `json:"colors,omitempty"`
	RadiusM     float64  `json:"radiusM,omitempty"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	VX          float64  `json:"vx"`
	VY          float64  `json:"vy"`
	StartX      float64  `json:"startX,omitempty"`
	StartY      float64  `json:"startY,omitempty"`
	TargetX     float64  `json:"targetX,omitempty"`
	TargetY     float64  `json:"targetY,omitempty"`
	LandRadiusM float64  `json:"landRadiusM,omitempty"`
	Lobbed      bool     `json:"lobbed,omitempty"`
	ArcProgress float64  `json:"arcProgress,omitempty"`
}

type MineView struct {
	ID      uint64  `json:"id"`
	OwnerID uint64  `json:"ownerId"`
	Elem    string  `json:"elem,omitempty"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Armed   bool    `json:"armed"`
	ArmPct  float64 `json:"armPct"`
	RadiusM float64 `json:"radiusM"`
}

type SlashView struct {
	ID         uint64   `json:"id"`
	OwnerID    uint64   `json:"ownerId"`
	Kind       string   `json:"kind"` // "WK" | "WP" | "WN" | "gunbutt" | "deflect" | "explosion" | "mini_explosion" | "beam" | "wf_wave" | "WC_land"
	SubKind    string   `json:"subKind,omitempty"`
	ComboStep  int      `json:"comboStep,omitempty"`
	Elem       string   `json:"elem,omitempty"`
	Color      string   `json:"color,omitempty"`
	Colors     []string `json:"colors,omitempty"`
	X          float64  `json:"x"`
	Y          float64  `json:"y"`
	Yaw        float64  `json:"yaw"`
	MinRadiusM float64  `json:"minRadiusM,omitempty"`
	RadiusM    float64  `json:"radiusM"`
	WidthM     float64  `json:"widthM,omitempty"`
	ArcDeg     float64  `json:"arcDeg"`
	TTL        float64  `json:"ttl"`
}

type SmokeView struct {
	ID      uint64  `json:"id"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	RadiusM float64 `json:"radiusM"`
	TTL     float64 `json:"ttl"`
}

type SoundPingView struct {
	ID   uint64  `json:"id"`
	Kind string  `json:"kind"` // "gunshot" | "explosion" | "deflect"
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	TTL  float64 `json:"ttl"`
}

type CombatFloatView struct {
	ID    uint64   `json:"id"`
	X     float64  `json:"x"`
	Y     float64  `json:"y"`
	Text  string   `json:"text"`
	Color string   `json:"color"` // "phys" | "elem" | "crit" | "shield" | "recoil" | "heal"
	Tags  []string `json:"tags,omitempty"`
	TTL   float64  `json:"ttl"`
}

type BagItemView struct {
	Slot        int      `json:"slot"` // 2..7
	TemplateID  string   `json:"templateId,omitempty"`
	ItemID      string   `json:"itemId,omitempty"`
	OriginName  string   `json:"originName,omitempty"`
	EnhanceLv   int      `json:"enhanceLv,omitempty"`
	BehaviorID  string   `json:"behaviorId,omitempty"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	Flags       []string `json:"flags,omitempty"`
	IsEquipment bool     `json:"isEquipment"`
	IsAmmo      bool     `json:"isAmmo,omitempty"`
	NeedsTarget bool     `json:"needsTarget,omitempty"`
	TargetKind  string   `json:"targetKind,omitempty"`
}

type TeammateView struct {
	ID           uint64  `json:"id"`
	Name         string  `json:"name"`
	Avatar       string  `json:"avatar"`
	MapID        int     `json:"mapId"`
	MapName      string  `json:"mapName"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	HP           int     `json:"hp"`
	MaxHP        int     `json:"maxHp"`
	WeaponKey    string  `json:"weaponKey"`
	Alive        bool    `json:"alive"`
	Disconnected bool    `json:"disconnected,omitempty"`
}

type LogEventPayload struct {
	Channel string `json:"channel"` // "combat" | "loot" | "system" | "chat_public" | "chat_team" | "broadcast"
	Sender  string `json:"sender,omitempty"`
	TeamID  string `json:"teamId,omitempty"`
	Text    string `json:"text"`
}
