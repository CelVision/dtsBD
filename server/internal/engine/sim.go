package engine

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

const (
	Dt                   = 1.0 / 30.0
	ActorRadius          = 0.45
	ChestOpenRadius      = 2.6
	CorpseInteractRadius = 2.5
	ItemPickupRadius     = 2.5
	MaxBagSlots          = 6
)

var stanceOrder = []string{"loot", "combat", "stealth_defend", "heal"}

// SessionStatusInfo summarizes a player's live room/AFK session state for lobby resume checks.
type SessionStatusInfo struct {
	Active            bool    `json:"active"`
	RoomID            string  `json:"roomId,omitempty"`
	RoomName          string  `json:"roomName,omitempty"`
	ActorID           uint64  `json:"actorId,omitempty"`
	ActorName         string  `json:"actorName,omitempty"`
	Alive             bool    `json:"alive"`
	MapID             int     `json:"mapId,omitempty"`
	MapName           string  `json:"mapName,omitempty"`
	MatchPhase        string  `json:"matchPhase,omitempty"`
	Disconnected      bool    `json:"disconnected"`
	AwayInLobby       bool    `json:"awayInLobby"`
	DisconnectLeftSec float64 `json:"disconnectLeftSec"`
}

// ChannelState tracks unified timed channeling (supply consumption, corpse looting, shop buy).
type ChannelState struct {
	Active        bool
	Kind          string // "consume" | "loot_corpse" | "buy_shop"
	Label         string
	TotalSec      float64
	LeftSec       float64
	MoveCancels   bool
	DamageCancels bool
	Slot          int
	CorpseID      uint64
	ItemIdx       int
	TargetSlot    int
}

// Actor represents a connected player or live AI bot inside one of the 11 active 60m x 60m maps.
type Actor struct {
	ID        uint64
	MapID     int
	Name      string
	IsBot     bool
	Tier      string // "player" | "minion" | "hologram" | "artisan" | "boss"
	Player    *PlayerRuntime
	NPC       *NPCRuntime
	NpcType   int
	NpcDefID  int
	Evolved   bool
	Level     int
	RadiusM   float64
	SpeedMult float64
	Avatar    string
	ClubID    int
	TeamID    string
	StanceIdx int
	X, Y      float64
	AimYaw    float64

	HP, MaxHP     int
	SP, MaxSP     int
	BaseAtt       int
	BaseDef       int
	SS            int
	MaxSS         int
	SingCD        float64
	RP            int
	Rage          int
	Money         int
	SkillPoints      int
	Exp              int
	Proficiencies    map[string]int
	SkillLevels      map[string]int
	SkillPointsSpent map[string]int
	SkillCDs         map[string]float64
	SkillUses        map[string]int
	SkillChoices     map[string]string
	EnchantStacks    map[string]int
	BuffTimers       map[string]float64
	ArmedSkillID     string
	PendingAtkSkill  string
	HitExpAt         map[uint64]float64
	WhiffExpAt       float64
	IceheartCDLeft   float64
	StationarySec    float64
	ActiveSwings     []ActiveMeleeSweep
	Equipment        map[string]*config.ItemSpec
	Injuries         string // subset of "hbaf"
	Ailments         string // subset of "puiew"
	DotAccum         float64
	LastDamagedAgo   float64
	HealRegenAccum   float64
	StaminaMoveAccum float64

	MagAmmo        int
	MagMax         int
	ReloadLeft     float64
	ReloadAmmoSlot int

	WasHoldingAttack bool
	IsAimingThrow    bool
	AimDistM         float64
	IsAtkCharging    bool
	AtkChargeElapsed float64
	BrickChaseLeft   float64
	WfComboToggle    int
	BurstDelivery    string
	BurstWepClass    string
	BurstRangeM      float64

	MobilityCD       float64
	ActiveCD         float64
	AttackCD         float64
	AttackWindup     float64
	PendingAtkCmd    string // "attack" | "stun"
	PendingBurstHits int
	BurstTimer       float64
	BurstAimYaw      float64
	BurstWepKey      string
	BurstArmedSkill  string
	ComboStep        int
	ComboResetT      float64
	ShieldFlashLeft  float64
	FireSlowLeft     float64
	RecoilFXKind     string
	RecoilFXLeft     float64

	// Club-specific mobility state
	DashLeft       float64
	DashVX, DashVY float64
	ChargeElapsed  float64
	IsCharging     bool
	StaggerLeft    float64
	PhaseWindup    float64
	PhaseLeft      float64
	SprintAccel    float64
	IsSprinting    bool
	CurrentSpeed   float64
	RollLeft       float64
	RollVX, RollVY float64
	IsStealthing   bool
	RevealedTimer  float64
	BushRevealLeft float64
	DeflectLeft    float64
	StunLeft       float64
	SlowLeft       float64
	RespawnLeft    float64
	Alive          bool
	Kills          int
	UnbrokenTalent bool
	BotPatrolAngle float64
	BotThinkTimer  float64
	BotStrafeDir   float64
	BotStrafeTimer float64

	// 3s + 1s Cross-map Teleport State Machine
	TeleportTargetID int
	TeleportLeft     float64 // counts down 4.0 -> 0.0 (4..3 cast, 3..2 transition, 2..1 materialize, 1..0 ghost)
	TeleportActive   bool
	TeleportMoved    bool
	Channel          ChannelState

	LastInput         protocol.InputFrame
	InputQueue        []protocol.InputFrame
	LastQueuedSeq     uint32
	ProcessedInputSeq uint32
	Inventory         []config.ItemSpec
}

type GroundItem struct {
	ID   uint64
	Item config.ItemSpec
	X, Y float64
	Tier string
}

type Chest struct {
	ID     uint64
	Tier   string // "large" | "small"
	X, Y   float64
	Opened bool
	Items  []config.ItemSpec
}

type Corpse struct {
	ID     uint64
	Name   string
	Avatar string
	X, Y   float64
	TTL    float64
	Money  int
	Items  []config.ItemSpec
}

type ActiveMeleeSweep struct {
	ID        uint64
	Kind      string
	Shape     string // "" | "sector" | "rect" | "whip"
	Yaw       float64
	MinRangeM float64
	RangeM    float64
	WidthM    float64
	ArcDeg    float64
	DashBackM float64
	Opts      CombatOpts
	StunSec   float64
	TTL       float64
	HitIDs    map[uint64]bool
}

type Projectile struct {
	ID              uint64
	OwnerID         uint64
	Kind            string // "bullet" | "talisman" | "thrown"
	WeaponKey       string
	DmgMult         float64
	WfSpFactor      float64
	X, Y            float64
	StartX, StartY  float64
	VX, VY          float64
	TargetX         float64
	TargetY         float64
	LandRadiusM     float64
	Lobbed          bool
	Damage          int
	SubPattern      string
	Shape           string
	Color           string
	Colors          []string
	RadiusM         float64
	SpeedCurve      string
	OrigSpeedMps    float64
	TraveledM       float64
	MaxRangeM       float64
	BaseYaw         float64
	AgeSec          float64
	CurvePhase      float64
	NoPierce        bool
	SkipMiniBlastFX bool
	EndBlastRadiusM float64
	SharedHitIDs    map[uint64]bool
	TrueDamage      int
	SlowSec         float64
	Ailment         string // optional "p" | "u" | "i"
	HomingDeg       float64
	DistLeft        float64
	ArmedSkill      string
	DistM           float64
	PierceObstacles bool
	PierceRemaining int
	HitIDs          map[uint64]bool
}

type Mine struct {
	ID            uint64
	OwnerID       uint64
	WeaponKey     string
	DmgMult       float64
	X, Y          float64
	ArmLeft       float64
	ArmTotal      float64
	RadiusM       float64
	Damage        int
	HighExplosive bool
	DoubleBlast   bool
	StealthBonus  float64
	FromCaution   bool
	ElemEx        string
	BurstWaves    int
}

type SlashFX struct {
	ID         uint64
	OwnerID    uint64
	Kind       string
	SubKind    string
	ComboStep  int
	Elem       string
	Color      string
	Colors     []string
	X, Y       float64
	Yaw        float64
	MinRadiusM float64
	RadiusM    float64
	WidthM     float64
	ArcDeg     float64
	TTL        float64
}

type SmokeCloud struct {
	ID      uint64
	X, Y    float64
	RadiusM float64
	TTL     float64
}

type SoundPing struct {
	ID   uint64
	Kind string
	X, Y float64
	TTL  float64
}

// MapZone isolates physics, chests, ground loot, traps, projectiles, mines, and grid per map ID.
type MapZone struct {
	Meta         ActiveMapMeta
	Grid         SpatialGrid
	ItemGrid     SpatialGrid
	Obstacles    []config.RectObstacle
	Bushes       []config.RectObstacle
	Scenery      []config.SceneryProp
	ChestAnchors []config.Vec2
	Chests       []*Chest
	Corpses     map[uint64]*Corpse
	Items       map[uint64]*GroundItem
	Traps       map[uint64]*Trap
	Projectiles map[uint64]*Projectile
	Mines       map[uint64]*Mine
	Slashes     []SlashFX
	Smokes      []SmokeCloud
	SoundPings          []SoundPing
	Floats              []CombatFloat
	PendingBlasts       []PendingBlastWave
	PendingBarrageShots []PendingBarrageShot
}

// SimWorld encapsulates the mutable 30Hz authoritative simulation across all active maps.
type SimWorld struct {
	mu            sync.Mutex
	Mode          string // "quick" | "demo"
	gd            *config.GameData
	rng           *rand.Rand
	nextID        uint64
	currentTick   uint64
	SimTimeSec    float64
	history       *PositionHistory
	expiredActors []uint64
	humanActors   []*Actor
	zones         map[int]*MapZone
	zoneOrder     []int
	actors        map[uint64]*Actor
	logs          map[uint64][]protocol.LogEventPayload
	Match         MatchState
}

func NewSimWorld(gd *config.GameData) *SimWorld {
	return NewSimWorldWithMode(gd, 20261128, "demo")
}

// NewSimWorldWithSeed initializes an authoritative 30Hz demo-mode world with a room-specific PRNG seed.
func NewSimWorldWithSeed(gd *config.GameData, seed int64) *SimWorld {
	return NewSimWorldWithMode(gd, seed, "demo")
}

// NewSimWorldWithMode initializes an authoritative 30Hz match world in "quick" (10-min legacy) or "demo" (sandbox) mode.
func NewSimWorldWithMode(gd *config.GameData, seed int64, mode string) *SimWorld {
	if mode != "quick" && mode != "demo" {
		mode = "quick"
	}
	rules := QuickModeRules()
	if mode == "demo" {
		rules = DemoModeRules()
	}
	w := &SimWorld{
		Mode:    mode,
		gd:      gd,
		rng:     rand.New(rand.NewSource(seed)),
		nextID:  100,
		history: NewPositionHistory(),
		zones:   make(map[int]*MapZone),
		actors:  make(map[uint64]*Actor),
		logs:    make(map[uint64][]protocol.LogEventPayload),
		Match: MatchState{
			Rules:       rules,
			Phase:       MatchPhaseActive,
			RestrictSec: rules.RestrictIntervalSec,
			Teams:       make(map[string]string),
			Vars:        make(map[string]any),
		},
	}
	w.seedUniverse()
	return w
}

func (w *SimWorld) MatchSnapshot() MatchState {
	w.mu.Lock()
	defer w.mu.Unlock()
	cp := w.Match
	cp.AreaOrder = append([]int(nil), w.Match.AreaOrder...)
	return cp
}

func (w *SimWorld) allocID() uint64 {
	w.nextID++
	return w.nextID
}

func (w *SimWorld) ActiveMapIDs() []int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]int(nil), w.zoneOrder...)
}

func (w *SimWorld) ZoneChestCount(mapID int) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	z := w.zones[mapID]
	if z == nil {
		return 0
	}
	return len(z.Chests)
}

func (w *SimWorld) seedUniverse() {
	metas := DrawQuickModeMaps(w.gd, w.rng)
	for _, meta := range metas {
		sp := BuildDefaultMapSpatial(meta)
		if mDef := w.gd.MapsByID[meta.ID]; mDef != nil && meta.BranchIdx >= 0 && meta.BranchIdx < len(mDef.Branches) {
			saved := mDef.Branches[meta.BranchIdx].Spatial
			if len(saved.Obstacles) > 0 || len(saved.Scenery) > 0 || len(saved.Bushes) > 0 {
				sp = saved
			} else if len(saved.ChestPoints) > 0 {
				sp.ChestPoints = append([]config.Vec2(nil), saved.ChestPoints...)
			}
		}
		z := &MapZone{
			Meta:         meta,
			Corpses:      make(map[uint64]*Corpse),
			Items:        make(map[uint64]*GroundItem),
			Traps:        make(map[uint64]*Trap),
			Projectiles:  make(map[uint64]*Projectile),
			Mines:        make(map[uint64]*Mine),
			Obstacles:    append([]config.RectObstacle(nil), sp.Obstacles...),
			Bushes:       append([]config.RectObstacle(nil), sp.Bushes...),
			Scenery:      append([]config.SceneryProp(nil), sp.Scenery...),
			ChestAnchors: append([]config.Vec2(nil), sp.ChestPoints...),
		}
		w.stockZoneChestsLocked(z)
		w.zones[meta.ID] = z
		w.zoneOrder = append(w.zoneOrder, meta.ID)
	}
	w.initMatchScheduleLocked()
	w.seedMapPoolsLocked(0)
	w.spawnInitialWave()
}

func (w *SimWorld) stockZoneChestsLocked(z *MapZone) {
	if z == nil {
		return
	}
	var largePts [][2]float64
	for _, cp := range z.ChestAnchors {
		if !circleHitsAnyObstacle(z, cp.X, cp.Y, 1.3) {
			largePts = append(largePts, [2]float64{cp.X, cp.Y})
			if len(largePts) >= 3 {
				break
			}
		}
	}
	if len(largePts) < 2 {
		for _, pt := range [][2]float64{{22, 22}, {68, 68}} {
			if len(largePts) >= 2 {
				break
			}
			px, py := pt[0], pt[1]
			if circleHitsAnyObstacle(z, px, py, 1.3) {
				px, py = w.findSafeSmallChestPos(z)
			}
			largePts = append(largePts, [2]float64{px, py})
		}
	}
	z.Chests = z.Chests[:0]
	if w.Mode == "quick" {
		// In quick mode, spawnStageLootAndTrapsLocked(0) packs authentic Stage-0/99 exclusives & high-tier loot cleanly.
		for _, pt := range largePts {
			z.Chests = append(z.Chests, &Chest{
				ID:    w.allocID(),
				Tier:  "large",
				X:     pt[0],
				Y:     pt[1],
				Items: nil,
			})
		}
		return
	}

	rarePool, groundPool := SplitMapLoot(w.gd, w.gd.MapsByID[z.Meta.ID], z.Meta.BranchIdx)
	for ci, pt := range largePts {
		var boxLoot []config.ItemSpec
		perChest := 5
		for k := 0; k < perChest; k++ {
			if len(rarePool) > 0 {
				it := rarePool[(ci*perChest+k)%len(rarePool)].Clone()
				_ = it.Compile()
				boxLoot = append(boxLoot, it)
			}
		}
		if len(boxLoot) == 0 {
			boxLoot = []config.ItemSpec{
				w.gd.NewItemBySpec(config.ItemSpec{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "精良长刀", Kind: "WK", Effect: 180, Stack: 35}),
			}
		}
		z.Chests = append(z.Chests, &Chest{
			ID:    w.allocID(),
			Tier:  "large",
			X:     pt[0],
			Y:     pt[1],
			Items: boxLoot,
		})
	}
	smallPts := [][2]float64{{33, 33}, {57, 33}, {33, 57}, {57, 57}}
	for ci, pt := range smallPts {
		sx, sy := pt[0], pt[1]
		if circleHitsAnyObstacle(z, sx, sy, 1.2) {
			sx, sy = w.findSafeSmallChestPos(z)
		}
		var cacheItems []config.ItemSpec
		for k := 0; k < 4 && len(groundPool) > 0; k++ {
			it := groundPool[(ci*4+k)%len(groundPool)].Clone()
			_ = it.Compile()
			cacheItems = append(cacheItems, it)
		}
		z.Chests = append(z.Chests, &Chest{
			ID:    w.allocID(),
			Tier:  "small",
			X:     sx,
			Y:     sy,
			Items: cacheItems,
		})
	}
}

func (w *SimWorld) seedMapPoolsLocked(stage int) {
	if w.Mode == "quick" {
		w.spawnStageLootAndTrapsLocked(stage)
		return
	}
	// Demo mode preserves deterministic 14-point training layout centered around (45,45)
	coords := [][2]float64{
		{40, 44}, {50, 44}, {45, 38}, {45, 51},
		{18, 45}, {72, 45}, {45, 16}, {45, 74},
		{22, 68}, {68, 22}, {33, 20}, {58, 70},
		{10, 10}, {80, 80},
	}
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		_, groundPool := SplitMapLoot(w.gd, w.gd.MapsByID[mid], z.Meta.BranchIdx)
		if mid == 0 {
			craftStarters := []config.ItemSpec{
				w.gd.NewItemBySpec(config.ItemSpec{Name: "杂炊", Kind: "HS", Effect: 60, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "松茸", Kind: "HH", Effect: 40, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "咖喱", Kind: "HS", Effect: 70, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 120, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "针筒", Kind: "Y", Effect: 1, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "疗伤药", Kind: "HH", Effect: 80, Stack: 2}),
			}
			for i, pt := range coords {
				var it config.ItemSpec
				if i < len(craftStarters) {
					it = craftStarters[i].Clone()
				} else if len(groundPool) > 0 {
					it = groundPool[(i-len(craftStarters))%len(groundPool)].Clone()
				} else {
					it = w.gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2})
				}
				lx, ly := pt[0], pt[1]
				if circleHitsAnyObstacle(z, lx, ly, 0.7) {
					lx, ly = w.findSafeLootSpawn(z)
				}
				iid := w.allocID()
				w.addGroundItemLocked(z, &GroundItem{ID: iid, Item: it, X: lx, Y: ly, Tier: "ground"})
			}
		} else {
			for i, pt := range coords {
				var it config.ItemSpec
				if len(groundPool) > 0 {
					it = groundPool[(i+mid)%len(groundPool)].Clone()
				} else {
					it = w.gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2})
				}
				lx, ly := pt[0], pt[1]
				if circleHitsAnyObstacle(z, lx, ly, 0.7) {
					lx, ly = w.findSafeLootSpawn(z)
				}
				iid := w.allocID()
				w.addGroundItemLocked(z, &GroundItem{ID: iid, Item: it, X: lx, Y: ly, Tier: "ground"})
			}
		}
	}
}

func (w *SimWorld) initMatchScheduleLocked() {
	var others []int
	hasMap0, hasMap33 := false, false
	for _, mid := range w.zoneOrder {
		if mid == 0 {
			hasMap0 = true
		} else if mid == 33 {
			hasMap33 = true
		} else {
			others = append(others, mid)
		}
	}
	w.rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })

	order := make([]int, 0, len(w.zoneOrder))
	if hasMap0 {
		order = append(order, 0)
	}
	if hasMap33 {
		order = append(order, 33)
	}
	order = append(order, others...)

	w.Match.Phase = MatchPhaseActive
	w.Match.RestrictStage = 0
	w.Match.RestrictSec = w.Match.Rules.RestrictIntervalSec
	w.Match.AreaOrder = order
	initClosed := w.Match.Rules.InitialRestricted
	if initClosed > len(order) {
		initClosed = len(order)
	}
	w.Match.RestrictedCount = initClosed
	w.Match.EndingType = ""
	w.Match.EndingReason = ""
	w.Match.WinnerName = ""
	w.Match.Hacked = false
	w.Match.HackLeftSec = 0
	w.Match.WeatherID = starterWeatherPool[w.rng.Intn(len(starterWeatherPool))]
	w.Match.Teams = make(map[string]string)
	if w.Match.Vars == nil {
		w.Match.Vars = make(map[string]any)
	}
	for i, mid := range order {
		if z := w.zones[mid]; z != nil {
			z.Meta.Restricted = i < initClosed
		}
	}
}

func (w *SimWorld) wgMagSize() int {
	if p, ok := w.gd.Weapons.Profiles["WG"]; ok && p.MagazineSize > 0 {
		return p.MagazineSize
	}
	return 12
}

func (w *SimWorld) equippedWeaponKey(a *Actor) string {
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "" {
		return "WN"
	}
	k := wep.Kind
	switch {
	case strings.HasPrefix(k, "WK"):
		return "WK"
	case strings.HasPrefix(k, "WP"):
		return "WP"
	case strings.HasPrefix(k, "WN"):
		return "WN"
	case strings.HasPrefix(k, "WC") || strings.HasPrefix(k, "WB"):
		return "WC"
	case strings.HasPrefix(k, "WJ"):
		return "WJ"
	case strings.HasPrefix(k, "WG"):
		return "WG"
	case strings.HasPrefix(k, "WD"):
		return "WD"
	case strings.HasPrefix(k, "WF"):
		return "WF"
	default:
		return "WN"
	}
}

func (w *SimWorld) isClubWeaponMatched(a *Actor) bool {
	if w.gd.ClubsByID[a.ClubID] == nil {
		return false
	}
	kind := "WN"
	if wep := a.Equipment["weapon"]; wep != nil && wep.Kind != "" {
		kind = wep.Kind
	}
	wepClubID, ok := ClubIDForWeaponKind(kind)
	return ok && wepClubID == a.ClubID
}

func (w *SimWorld) magSizeForWeapon(wepKey string) int {
	if p, ok := w.gd.Weapons.Profiles[wepKey]; ok && p.MagazineSize > 0 {
		return p.MagazineSize
	}
	return w.wgMagSize()
}

func (w *SimWorld) maxDeployedMines(a *Actor) int {
	base := 1
	if p, ok := w.gd.Weapons.Profiles["WD"]; ok && p.BaseMaxMines > 0 {
		base = p.BaseMaxMines
	}
	if !w.isClubWeaponMatched(a) {
		return base
	}
	return base + a.SkillLevels["wd_multi_mine"]
}

func (w *SimWorld) AddPlayer(name, avatar string, clubID int) uint64 {
	return w.AddPlayerWithUser(0, name, avatar, clubID)
}

func (w *SimWorld) AddPlayerWithUser(userID int64, name, avatar string, clubID int) uint64 {
	return w.AddPlayerWithEntrySpec(userID, name, avatar, clubID, nil, 0)
}

// AddPlayerWithEntrySpec inserts a human player into the match:
// - In quick mode: applies rolled valid.php starter equipment & stats (or rolls fresh if ticket is nil)
//   and places the player onto an open non-restricted map (never restricted无月之影 Map 0).
// - In demo mode: keeps sandbox starter loadout at (30,30) Map 0 for deterministic developer testing.
func (w *SimWorld) AddPlayerWithEntrySpec(userID int64, name, avatar string, clubID int, ticket *EntryRollTicket, preferSpawnMapID int) uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.gd.ClubsByID[clubID]; !ok {
		clubID = 2
	}
	id := w.allocID()
	club := w.gd.ClubsByID[clubID]
	prof := w.gd.Weapons.Profiles[club.PrimaryWeaponKey]

	gender := "f"
	if strings.HasPrefix(avatar, "m_") {
		gender = "m"
	}

	spawnMapID := 0
	spawnX, spawnY := MapCenter, MapCenter
	baseAtt, baseDef := 48, 22
	maxHP, maxSP := 400, 400
	initMoney, initSkillPts, initExp := 1200, 5, 0
	defWepStack := -1
	if club.PrimaryWeaponKey == "WG" {
		defWepStack = w.magSizeForWeapon("WG")
	} else if club.PrimaryWeaponKey == "WJ" {
		defWepStack = w.magSizeForWeapon("WJ")
	}
	demoWep := w.gd.NewItemBySpec(config.ItemSpec{Name: prof.Name, Kind: club.PrimaryWeaponKey, Effect: 95, Stack: defWepStack})
	eq := map[string]*config.ItemSpec{
		"weapon": &demoWep,
	}
	inv := []config.ItemSpec{
		w.gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 120, Stack: 3}),
		w.gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2}),
		w.gd.NewItemBySpec(config.ItemSpec{Name: "制式长刀", Kind: "WK", Effect: 145, Stack: 40}),
	}
	if clubID == 4 {
		inv = append(inv, w.gd.NewItemBySpec(config.ItemSpec{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 24}))
	}

	var motto, killMsg, lastWord string
	if w.Mode == "quick" || ticket != nil {
		var rolled EntryRollTicket
		if ticket != nil {
			rolled = *ticket
			if rolled.Gender == "m" || rolled.Gender == "f" {
				gender = rolled.Gender
			}
			motto = rolled.Motto
			killMsg = rolled.KillMsg
			lastWord = rolled.LastWord
		} else {
			rolled = RollEntryStarterLoadout(w.gd, w.rng, "", userID, gender, w.Match.RestrictStage, w.Match.Rules.AreaAdd)
		}
		baseAtt = rolled.BaseAtt
		baseDef = rolled.BaseDef
		maxHP = rolled.MaxHP
		maxSP = rolled.MaxSP
		initMoney = rolled.Money
		initSkillPts = 0
		initExp = rolled.Exp
		wepCopy := rolled.Weapon.Clone()
		bodyCopy := rolled.Body.Clone()
		_ = wepCopy.Compile()
		_ = bodyCopy.Compile()
		eq = map[string]*config.ItemSpec{
			"weapon": &wepCopy,
			"body":   &bodyCopy,
		}
		inv = make([]config.ItemSpec, len(rolled.Bag))
		for i := range rolled.Bag {
			inv[i] = rolled.Bag[i].Clone()
			_ = inv[i].Compile()
		}
		spawnMapID = w.pickDefaultOpenSpawnMapLocked(preferSpawnMapID)
		if sz := w.zones[spawnMapID]; sz != nil {
			spawnX, spawnY = w.findSafeTeleportSpawn(sz)
		}
	}

	w.actors[id] = &Actor{
		ID:             id,
		MapID:          spawnMapID,
		Name:           name,
		Tier:           "player",
		Player:         &PlayerRuntime{UserID: userID, Gender: gender, Motto: motto, KillMsg: killMsg, LastWord: lastWord, CustomVars: make(map[string]any)},
		Level:          0,
		RadiusM:        ActorRadius,
		SpeedMult:      1.0,
		Avatar:         avatar,
		ClubID:         clubID,
		StanceIdx:      0,
		X:              spawnX,
		Y:              spawnY,
		HP:             maxHP,
		MaxHP:          maxHP,
		SP:             maxSP,
		MaxSP:          maxSP,
		BaseAtt:        baseAtt,
		BaseDef:        baseDef,
		SS:             100,
		MaxSS:          100,
		Money:          initMoney,
		SkillPoints:    initSkillPts,
		Exp:            initExp,
		LastDamagedAgo: 10.0,
		ReloadAmmoSlot: -1,
		Proficiencies: map[string]int{
			"WP": 20, "WK": 20, "WC": 20, "WG": 20, "WD": 20, "WF": 20,
		},
		SkillLevels:      map[string]int{},
		SkillPointsSpent: map[string]int{},
		SkillCDs:         map[string]float64{},
		SkillUses:        map[string]int{},
		SkillChoices:     map[string]string{},
		EnchantStacks:    map[string]int{},
		BuffTimers:       map[string]float64{},
		HitExpAt:         map[uint64]float64{},
		Equipment:        eq,
		Alive:            true,
		Inventory:        inv,
	}
	w.syncActorGunStateLocked(w.actors[id])
	initActorSkillDefaults(w.actors[id])
	applyClubStarterProficiency(w.actors[id])
	if w.Mode == "quick" && initExp > 0 {
		w.checkLevelUpLocked(w.actors[id])
	}
	w.Match.ValidPlayers++
	w.Match.AlivePlayers++
	if sz := w.zones[spawnMapID]; sz != nil && w.Mode == "quick" {
		w.pushLog(id, "system", fmt.Sprintf("降落至安全区「%s」，欢迎来到 11 图快速模式（10 分钟一禁｜天气：%s）。", sz.Meta.Name, WeatherName(w.Match.WeatherID)))
	} else {
		w.pushLog(id, "system", fmt.Sprintf("进入 11 图快速模式（初始 2 禁 / 每禁 +3 图 / 3 禁后强制结束｜当前天气：%s）。", WeatherName(w.Match.WeatherID)))
	}
	return id
}

func (w *SimWorld) RemovePlayer(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.removePlayerLocked(id)
}

func (w *SimWorld) removePlayerLocked(id uint64) {
	oldTeam := ""
	if a, ok := w.actors[id]; ok {
		oldTeam = a.TeamID
	}
	delete(w.actors, id)
	delete(w.logs, id)
	w.cleanupEmptyTeamLocked(oldTeam)
	w.recountPlayersLocked()
}

func (w *SimWorld) HasActor(id uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.actors[id]
	return ok
}

func (w *SimWorld) SetPlayerSessionToken(id uint64, token string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a, ok := w.actors[id]; ok && a.Player != nil {
		a.Player.SessionToken = token
	}
}

// SetPlayerDeclarations applies/updates a human player's motto, kill message, and last word.
func (w *SimWorld) SetPlayerDeclarations(actorID uint64, motto, killMsg, lastWord string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || a.IsBot || a.Player == nil {
		return
	}
	if s := clampEntryDeclText(motto, 80); s != "" {
		a.Player.Motto = s
	}
	if s := clampEntryDeclText(killMsg, 80); s != "" {
		a.Player.KillMsg = s
	}
	if s := clampEntryDeclText(lastWord, 80); s != "" {
		a.Player.LastWord = s
	}
}

func (w *SimWorld) MarkPlayerDisconnected(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot || a.Player == nil {
		return
	}
	a.Player.Disconnected = true
	a.Player.AwayInLobby = false
	a.Player.DisconnectLeftSec = DisconnectGraceSec
	resetActorInputLocked(a)
	a.Channel = ChannelState{}
	a.IsCharging = false
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.BushRevealLeft = 0
	if a.TeamID != "" {
		for _, other := range w.actors {
			if other.ID != a.ID && !other.IsBot && other.TeamID == a.TeamID {
				w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」暂离断线（角色保留 %.0f 秒等待重连）。", a.Name, DisconnectGraceSec))
			}
		}
	}
}

// MarkPlayerAwayInLobby marks an intentional return-to-lobby state with a 15-minute AFK execution countdown.
func (w *SimWorld) MarkPlayerAwayInLobby(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot || a.Player == nil {
		return
	}
	a.Player.Disconnected = true
	a.Player.AwayInLobby = true
	a.Player.DisconnectLeftSec = LobbyAfkKillSec
	resetActorInputLocked(a)
	a.Channel = ChannelState{}
	a.IsCharging = false
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.BushRevealLeft = 0
	if a.TeamID != "" {
		for _, other := range w.actors {
			if other.ID != a.ID && !other.IsBot && other.TeamID == a.TeamID {
				w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」已返回大厅进入挂机状态（%.0f 分钟未返回将被系统斩杀）。", a.Name, LobbyAfkKillSec/60.0))
			}
		}
	}
}

// GetPlayerSessionStatus returns live read-only actor & match status for reconnect/resume UI.
func (w *SimWorld) GetPlayerSessionStatus(id uint64) (SessionStatusInfo, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot || a.Player == nil {
		return SessionStatusInfo{Active: false}, false
	}
	mapName := ""
	if z := w.zones[a.MapID]; z != nil {
		mapName = z.Meta.Name
	}
	return SessionStatusInfo{
		Active:            true,
		ActorID:           a.ID,
		ActorName:         a.Name,
		Alive:             a.Alive,
		MapID:             a.MapID,
		MapName:           mapName,
		MatchPhase:        string(w.Match.Phase),
		Disconnected:      a.Player.Disconnected,
		AwayInLobby:       a.Player.AwayInLobby,
		DisconnectLeftSec: a.Player.DisconnectLeftSec,
	}, true
}

func (w *SimWorld) MarkPlayerReconnected(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot {
		return
	}
	wasAway := false
	if a.Player != nil {
		wasAway = a.Player.AwayInLobby
		a.Player.Disconnected = false
		a.Player.AwayInLobby = false
		a.Player.DisconnectLeftSec = 0
	}
	resetActorInputLocked(a)
	if wasAway {
		w.pushLog(id, "system", "已返回战场，解除挂机状态并恢复角色控制权！")
	} else {
		w.pushLog(id, "system", "断线重连成功，已无缝恢复战场控制权！")
	}
	if a.TeamID != "" {
		for _, other := range w.actors {
			if other.ID != a.ID && !other.IsBot && other.TeamID == a.TeamID {
				w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」已重新连接回到战场。", a.Name))
			}
		}
	}
}

func (w *SimWorld) DrainExpiredActors() []uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.expiredActors) == 0 {
		return nil
	}
	out := make([]uint64, len(w.expiredActors))
	copy(out, w.expiredActors)
	w.expiredActors = nil
	return out
}

func (w *SimWorld) recountPlayersLocked() {
	valid, alive, dead := 0, 0, 0
	for _, a := range w.actors {
		if a.IsBot {
			continue
		}
		valid++
		if a.Alive {
			alive++
		} else {
			dead++
		}
	}
	w.Match.ValidPlayers = valid
	w.Match.AlivePlayers = alive
	w.Match.DeadPlayers = dead
}

func (w *SimWorld) GetActorCopy(id uint64) (Actor, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return Actor{}, false
	}
	cp := *a
	return cp, true
}

const maxInputQueueLen = 12

func resetActorInputLocked(a *Actor) {
	if a == nil {
		return
	}
	a.LastInput = protocol.InputFrame{}
	a.InputQueue = nil
	a.LastQueuedSeq = 0
	a.ProcessedInputSeq = 0
}

func (w *SimWorld) SetInput(id uint64, in protocol.InputFrame) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	if in.Seq == 0 {
		a.InputQueue = a.InputQueue[:0]
		prevBits := a.LastInput.ActionBit
		edgeBits := (prevBits | in.ActionBit) & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
		a.LastInput = in
		a.LastInput.ActionBit = (in.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack)) | edgeBits
		return
	}
	if a.LastQueuedSeq > 10 && in.Seq < 5 {
		resetActorInputLocked(a)
	}
	if in.Seq <= a.LastQueuedSeq {
		return
	}
	a.LastQueuedSeq = in.Seq
	a.InputQueue = append(a.InputQueue, in)
	if len(a.InputQueue) > maxInputQueueLen {
		droppedEdge := a.InputQueue[0].ActionBit & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
		a.InputQueue[1].ActionBit |= droppedEdge
		a.InputQueue = a.InputQueue[1:]
	}
}

func (w *SimWorld) SwitchClub(id uint64, clubID int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	c, exists := w.gd.ClubsByID[clubID]
	if !exists {
		return
	}
	a.ClubID = clubID
	prof := w.gd.Weapons.Profiles[c.PrimaryWeaponKey]
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	defWepStack := -1
	if c.PrimaryWeaponKey == "WG" {
		defWepStack = w.magSizeForWeapon("WG")
	} else if c.PrimaryWeaponKey == "WJ" {
		defWepStack = w.magSizeForWeapon("WJ")
	}
	switchedWep := w.gd.NewItemBySpec(config.ItemSpec{Name: prof.Name, Kind: c.PrimaryWeaponKey, Effect: 95, Stack: defWepStack})
	a.Equipment["weapon"] = &switchedWep
	a.IsCharging = false
	a.ChargeElapsed = 0
	a.DashLeft = 0
	a.PhaseLeft = 0
	a.PhaseWindup = 0
	a.RollLeft = 0
	a.SprintAccel = 0
	a.IsSprinting = false
	a.IsStealthing = false
	a.RevealedTimer = 0
	a.BushRevealLeft = 0
	a.StaggerLeft = 0
	a.DeflectLeft = 0
	a.ReloadLeft = 0
	a.FireSlowLeft = 0
	a.ReloadAmmoSlot = -1
	w.syncActorGunStateLocked(a)
	a.PendingBurstHits = 0
	a.BurstTimer = 0
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.ComboStep = 0
	a.MobilityCD = 0
	a.ActiveCD = 0
	a.ArmedSkillID = ""
	a.PendingAtkSkill = ""
	initActorSkillDefaults(a)
	applyClubStarterProficiency(a)
	if (c.PrimaryWeaponKey == "WG" || c.PrimaryWeaponKey == "WJ") && w.findCompatibleAmmoSlot(a, a.Equipment["weapon"]) < 0 && len(a.Inventory) < MaxBagSlots {
		ammoItem := w.gd.NewItemBySpec(config.ItemSpec{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 24})
		if c.PrimaryWeaponKey == "WJ" {
			ammoItem = w.gd.NewItemBySpec(config.ItemSpec{Name: "重装子弹", Kind: "GBh", Effect: 1, Stack: 6})
		}
		a.Inventory = append(a.Inventory, ammoItem)
	}
	w.pushLog(id, "system", fmt.Sprintf("切换主武器与社团：%s（%s｜位移：%s）", c.Name, c.PrimaryWeaponKey, c.Mobility.Name))
}

func (w *SimWorld) CycleStance(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	a.StanceIdx = (a.StanceIdx + 1) % len(stanceOrder)
	st := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	w.pushLog(id, "system", fmt.Sprintf("姿态切换为「%s」（遇敌视野 %.1fm｜探物圈 %.1fm）", st.Label, st.EnemyVisionM, st.ItemSenseM))
}

func (w *SimWorld) ToggleUnbrokenTalent(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	a.UnbrokenTalent = !a.UnbrokenTalent
	state := "关闭（攻击打断投系疾跑）"
	if a.UnbrokenTalent {
		state = "点亮（投系疾跑可边跑边投）"
	}
	w.pushLog(id, "system", "天赋「疾跑不断流」已"+state)
}

func (w *SimWorld) Interact(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}

	// 1. Open nearest unopened chest within ChestOpenRadius WITHOUT dumping loot on the floor.
	var bestUnopened *Chest
	bestChestD2 := ChestOpenRadius * ChestOpenRadius
	for _, ch := range z.Chests {
		if ch.Opened || segmentBlockedByVisionWall(z, a.X, a.Y, ch.X, ch.Y) {
			continue
		}
		d2 := TorusDistSq(a.X, a.Y, ch.X, ch.Y, MapSize)
		if d2 <= bestChestD2 {
			bestChestD2 = d2
			bestUnopened = ch
		}
	}
	if bestUnopened != nil {
		spCost := 0
		label := "小型补给箱"
		if bestUnopened.Tier == "large" {
			spCost = 10
			label = "稀有补给宝箱"
		}
		if spCost > 0 && a.SP < spCost {
			w.pushLog(id, "system", fmt.Sprintf("体力不足 %d，无法撬开「%s」！", spCost, label))
			return
		}
		a.SP -= spCost
		bestUnopened.Opened = true
		if len(bestUnopened.Items) == 0 {
			bestUnopened.Items = []config.ItemSpec{w.gd.NewItemBySpec(config.ItemSpec{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1})}
		}
		w.pushLog(id, "loot", fmt.Sprintf("开启「%s」（内含 %d 格物资），请在附近栏直接拿取。", label, len(bestUnopened.Items)))
		return
	}

	// 2. Pick up nearest loose ground item within ItemPickupRadius.
	var best *GroundItem
	bestDist := ItemPickupRadius * ItemPickupRadius
	candIDs := z.ItemGrid.QueryRadius(a.X, a.Y, ItemPickupRadius)
	for _, gid := range candIDs {
		gi := z.Items[gid]
		if gi == nil {
			continue
		}
		d2 := TorusDistSq(a.X, a.Y, gi.X, gi.Y, MapSize)
		if d2 <= bestDist && !segmentBlockedByVisionWall(z, a.X, a.Y, gi.X, gi.Y) {
			bestDist = d2
			best = gi
		}
	}
	if best != nil {
		if destKind, slot, merged, totalStk := w.acquireItemLocked(a, best.Item.Clone()); slot > 0 {
			w.removeGroundItemLocked(z, best.ID)
			w.pushLog(id, "loot", formatAcquireLog("拾取", best.Item.Name, destKind, slot, merged, totalStk))
			return
		}
		w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法自动拾取「%s」（请从黄框/附近栏拖至 2~7 号槽位替换）。", best.Item.Name))
		return
	}

	// 3. Fallback: if standing beside an already-opened non-empty chest, grab its first item.
	for _, ch := range z.Chests {
		if ch.Opened && len(ch.Items) > 0 && TorusDistSq(a.X, a.Y, ch.X, ch.Y, MapSize) <= ChestOpenRadius*ChestOpenRadius && !segmentBlockedByVisionWall(z, a.X, a.Y, ch.X, ch.Y) {
			w.lootChestItemLocked(a, z, ch, 0, 0)
			return
		}
	}
	w.pushLog(id, "loot", "脚下或宝箱交互范围内暂无可拾取物。")
}

// LootChestItem extracts an item directly from an opened chest container within ChestOpenRadius.
func (w *SimWorld) LootChestItem(id uint64, chestID uint64, itemIdx int, targetSlot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	var target *Chest
	for _, ch := range z.Chests {
		if ch.ID == chestID {
			target = ch
			break
		}
	}
	if target == nil {
		return
	}
	if !target.Opened {
		w.pushLog(id, "loot", "宝箱尚未开启，请先按 [F] 打开宝箱。")
		return
	}
	if TorusDistSq(a.X, a.Y, target.X, target.Y, MapSize) > ChestOpenRadius*ChestOpenRadius || segmentBlockedByVisionWall(z, a.X, a.Y, target.X, target.Y) {
		w.pushLog(id, "loot", "距离宝箱过远或视线受墙体阻挡，请走近无遮挡位置后再拿取。")
		return
	}
	w.lootChestItemLocked(a, z, target, itemIdx, targetSlot)
}

func (w *SimWorld) lootChestItemLocked(a *Actor, z *MapZone, ch *Chest, itemIdx int, targetSlot int) {
	if itemIdx < 0 || itemIdx >= len(ch.Items) {
		return
	}
	item := ch.Items[itemIdx].Clone()
	_ = item.Compile()

	if targetSlot == 1 {
		displaced, okEquip := w.equipOrMergeToWeaponLocked(a, z, item, "从宝箱拿取")
		if !okEquip {
			return
		}
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		if displaced != nil {
			ch.Items = append(ch.Items, *displaced)
			w.pushLog(a.ID, "loot", fmt.Sprintf("原武器「%s」暂存回箱内。", displaced.Name))
		}
		return
	}

	if targetSlot >= 2 && targetSlot <= 7 {
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		if existing, hasOld := w.bagSlotPtrLocked(a, targetSlot); hasOld {
			_ = existing.Compile()
			if okMerge, _ := canMergeItems(existing, &item, true); okMerge {
				mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(existing, &item)
				w.pushLog(a.ID, "loot", formatManualMergeLog("从宝箱拿取", item.Name, targetSlot, mergedStk, turnedPoison, anyPoison))
				return
			}
			oldItem := existing.Clone()
			w.setBagSlotLocked(a, targetSlot, item)
			ch.Items = append(ch.Items, oldItem)
			w.pushLog(a.ID, "loot", fmt.Sprintf("从宝箱拿取「%s」替换 %d 号位，「%s」换回箱内。", item.Name, targetSlot, oldItem.Name))
		} else {
			w.setBagSlotLocked(a, targetSlot, item)
			w.pushLog(a.ID, "loot", fmt.Sprintf("从宝箱拿取「%s」放入背包 %d 号位。", item.Name, targetSlot))
		}
		return
	}

	if destKind, slot, merged, totalStk := w.acquireItemLocked(a, item); slot > 0 {
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		w.pushLog(a.ID, "loot", formatAcquireLog("从宝箱拿取", item.Name, destKind, slot, merged, totalStk))
		return
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("包裹已满，无法拿取「%s」（请从附近/扩展栏拖入 2~7 号位替换）。", item.Name))
}

func (w *SimWorld) UseBagSlot(id uint64, hotbarSlot int) {
	w.UseBagSlotWithTarget(id, hotbarSlot, 0, "")
}

func (w *SimWorld) DetonateMines(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	w.detonateMinesLocked(a)
}

func bushIndexAt(z *MapZone, x, y float64) int {
	if z == nil {
		return -1
	}
	for i, b := range z.Bushes {
		if x >= b.X && x <= b.X+b.W && y >= b.Y && y <= b.Y+b.H {
			return i
		}
	}
	return -1
}

func actorInBush(z *MapZone, a *Actor) bool {
	if z == nil || a == nil {
		return false
	}
	return bushIndexAt(z, a.X, a.Y) >= 0
}

func actorInSmokeOrBush(z *MapZone, a *Actor) bool {
	if z == nil || a == nil {
		return false
	}
	if bushIndexAt(z, a.X, a.Y) >= 0 {
		return true
	}
	for _, sm := range z.Smokes {
		if TorusDistSq(a.X, a.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM {
			return true
		}
	}
	return false
}

func (w *SimWorld) detonateMinesLocked(a *Actor) {
	id := a.ID
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	initActorSkillDefaults(a)
	hasReadyMine := false
	for _, m := range z.Mines {
		if m.OwnerID == id && m.ArmLeft == 0 {
			hasReadyMine = true
			break
		}
	}
	armedSkill := ""
	if hasReadyMine && (a.ArmedSkillID == "c5_higheg" || a.ArmedSkillID == "c5_double") {
		armedSkill = w.consumeArmedSkillLocked(a)
	}
	sneakBonus := 0.0
	if a.ClubID == 5 && (a.IsStealthing || a.RevealedTimer > 0 || actorInSmokeOrBush(z, a)) {
		if slv := clampInt(a.SkillLevels["c5_sneak"], 0, 5); slv > 0 {
			sneakBonus = 0.05 * float64(slv)
		}
	}
	cautionReusePct := 0
	if a.ClubID == 5 {
		cautionReusePct = clampInt(a.SkillLevels["c5_caution"], 0, 5) * 4
	}

	exploded := 0
	var reused []Mine
	var wave0Entries []detonateMineEntry
	maxWaves := 1
	for mid, m := range z.Mines {
		if m.OwnerID != id || m.ArmLeft > 0 {
			continue
		}
		delete(z.Mines, mid)
		exploded++

		highEx := m.HighExplosive || armedSkill == "c5_higheg"
		doubleBlast := m.DoubleBlast || armedSkill == "c5_double"
		rad := m.RadiusM
		if highEx || doubleBlast {
			rad *= 1.30
		}
		mult := m.DmgMult
		if mult <= 0 {
			mult = 1.65
		}
		wk := m.WeaponKey
		if wk == "" {
			wk = "WD"
		}
		sb := math.Max(m.StealthBonus, sneakBonus)
		srcLabel := "引爆爆破"
		if highEx {
			srcLabel = "高能爆破"
		} else if doubleBlast {
			srcLabel = "双响连爆"
		}
		mineArmedTag := ""
		if highEx {
			mineArmedTag = "c5_higheg"
		} else if doubleBlast {
			mineArmedTag = "c5_double"
		}

		waves := 1
		if m.BurstWaves > 1 {
			waves = m.BurstWaves
		}
		if doubleBlast {
			waves++
		}
		if waves > maxWaves {
			maxWaves = waves
		}
		elemEx := m.ElemEx
		if elemEx == "" && highEx {
			elemEx = "u"
		}

		wave0Entries = append(wave0Entries, detonateMineEntry{
			X:            m.X,
			Y:            m.Y,
			Rad:          rad,
			DmgMult:      mult,
			StealthBonus: sb,
			WeaponKey:    wk,
			SrcLabel:     srcLabel,
			ArmedTag:     mineArmedTag,
			ElemEx:       elemEx,
			HighEx:       highEx,
			Waves:        waves,
		})

		if cautionReusePct > 0 && !m.FromCaution && w.rng.Intn(100) < cautionReusePct {
			reused = append(reused, Mine{
				ID:          w.allocID(),
				OwnerID:     id,
				WeaponKey:   wk,
				DmgMult:     mult * 0.85,
				X:           m.X,
				Y:           m.Y,
				ArmLeft:     0.4,
				ArmTotal:    0.4,
				RadiusM:     m.RadiusM,
				Damage:      m.Damage,
				FromCaution: true,
				ElemEx:      m.ElemEx,
				BurstWaves:  m.BurstWaves,
			})
		}
	}

	mineHits := w.executeBlastWaveLocked(z, a, id, wave0Entries, nil, 0)
	for wIdx := 1; wIdx < maxWaves; wIdx++ {
		var laterEntries []detonateMineEntry
		for _, dm := range wave0Entries {
			if dm.Waves > wIdx {
				laterEntries = append(laterEntries, dm)
			}
		}
		if len(laterEntries) > 0 {
			z.PendingBlasts = append(z.PendingBlasts, PendingBlastWave{
				Delay:   0.22 * float64(wIdx),
				OwnerID: id,
				Entries: laterEntries,
				HitIDs:  make(map[uint64]bool),
			})
		}
	}
	for i := range reused {
		rm := reused[i]
		z.Mines[rm.ID] = &rm
	}
	if len(reused) > 0 && !a.IsBot {
		w.pushLog(id, "combat", fmt.Sprintf("「谨慎」陷阱复用触发，%d 枚地雷残留并将在 0.4s 后重新武装！", len(reused)))
	}
	if exploded > 0 && mineHits == 0 && a.ClubID == 5 && !a.IsBot {
		if w.SimTimeSec-a.WhiffExpAt >= 1.5 {
			a.WhiffExpAt = w.SimTimeSec
			a.Exp++
			w.pushLog(id, "combat", "「反思」空爆感悟：经验值 +1。")
			w.checkLevelUpLocked(a)
		}
	}
	if !a.IsBot {
		if exploded > 0 {
			w.pushLog(id, "combat", fmt.Sprintf("手动引爆 %d 枚已部署地雷！", exploded))
		} else {
			w.pushLog(id, "combat", "暂无进入就绪状态的地雷可引爆。")
		}
	}
}

// ParticipantResult captures per-player stats when settling a finished room match.
type ParticipantResult struct {
	UserID      int64  `json:"userId"`
	Name        string `json:"name"`
	ClubID      int    `json:"clubId"`
	Kills       int    `json:"kills"`
	DamageDealt int    `json:"damageDealt"`
	SurvivalSec int    `json:"survivalSec"`
	Alive       bool   `json:"alive"`
	Money       int    `json:"money"`
}

func (w *SimWorld) ExportParticipants() []ParticipantResult {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]ParticipantResult, 0, len(w.actors))
	for _, a := range w.actors {
		if a.IsBot {
			continue
		}
		res := ParticipantResult{
			Name:   a.Name,
			ClubID: a.ClubID,
			Kills:  a.Kills,
			Alive:  a.Alive,
			Money:  a.Money,
		}
		if a.Player != nil {
			res.UserID = a.Player.UserID
			res.DamageDealt = a.Player.DamageDealt
			res.SurvivalSec = int(a.Player.SurvivalSec)
		}
		out = append(out, res)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Alive != out[j].Alive {
			return out[i].Alive
		}
		if out[i].Kills != out[j].Kills {
			return out[i].Kills > out[j].Kills
		}
		return out[i].DamageDealt > out[j].DamageDealt
	})
	return out
}

func (w *SimWorld) BroadcastAdminNotice(text string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.broadcastGlobalLog("broadcast", "【全服管理员公告】"+text)
}

func (w *SimWorld) AdminAdvanceRestriction() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.advanceRestrictionStageLocked(true)
}

func (w *SimWorld) AdminSetGameData(gd *config.GameData) {
	if gd == nil {
		return
	}
	w.mu.Lock()
	w.gd = gd
	w.mu.Unlock()
}

func (w *SimWorld) AdminResetMatch() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.resetMatchLocked(0, false)
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【管理员重置】本房间已重置回 0禁 初始状态（初始 2 禁，天气：%s）。", WeatherName(w.Match.WeatherID)))
}

// AdminActorSummary exposes active human player actors in a room for admin catalog/item tooling.
type AdminActorSummary struct {
	ActorID    uint64 `json:"actorId"`
	UserID     int64  `json:"userId"`
	Name       string `json:"name"`
	Alive      bool   `json:"alive"`
	MapID      int    `json:"mapId"`
	MapName    string `json:"mapName"`
	ClubID     int    `json:"clubId"`
	WeaponName string `json:"weaponName"`
	WeaponTID  string `json:"weaponTemplateId,omitempty"`
}

// ListPlayerActors returns a snapshot of non-bot actors currently registered in this room.
func (w *SimWorld) ListPlayerActors() []AdminActorSummary {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]AdminActorSummary, 0, len(w.actors))
	for _, a := range w.actors {
		if a == nil || a.IsBot {
			continue
		}
		var uid int64
		if a.Player != nil {
			uid = a.Player.UserID
		}
		mName := ""
		if z := w.zones[a.MapID]; z != nil {
			mName = z.Meta.Name
		}
		wepName, wepTID := "", ""
		if a.Equipment != nil && a.Equipment["weapon"] != nil {
			wepName = a.Equipment["weapon"].Name
			wepTID = a.Equipment["weapon"].TemplateID
		}
		out = append(out, AdminActorSummary{
			ActorID:    a.ID,
			UserID:     uid,
			Name:       a.Name,
			Alive:      a.Alive,
			MapID:      a.MapID,
			MapName:    mName,
			ClubID:     a.ClubID,
			WeaponName: wepName,
			WeaponTID:  wepTID,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ActorID < out[j].ActorID })
	return out
}

// AdminGrantItem instantiates an isolated catalog item (with optional overrides) into an actor's bag or ground.
func (w *SimWorld) AdminGrantItem(targetActorID uint64, templateID string, effectOverride, stackOverride *int, flagsOverride []string) (config.ItemSpec, string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.gd == nil {
		return config.ItemSpec{}, "", fmt.Errorf("game data unavailable")
	}
	tid := strings.TrimSpace(templateID)
	inst, ok := w.gd.NewItem(tid)
	if !ok {
		return config.ItemSpec{}, "", fmt.Errorf("未找到图鉴模板 ID: %q", tid)
	}
	if effectOverride != nil {
		inst.Effect = *effectOverride
	}
	if stackOverride != nil {
		inst.Stack = *stackOverride
	}
	if flagsOverride != nil {
		inst.Flags = append([]string(nil), flagsOverride...)
	}
	_ = inst.Compile()

	var target *Actor
	if targetActorID > 0 {
		cand := w.actors[targetActorID]
		if cand == nil || cand.IsBot {
			return config.ItemSpec{}, "", fmt.Errorf("目标玩家角色 %d 不存在", targetActorID)
		}
		target = cand
	} else {
		var bestID uint64
		for id, a := range w.actors {
			if a != nil && !a.IsBot && a.Alive && (target == nil || id < bestID) {
				target = a
				bestID = id
			}
		}
		if target == nil {
			return config.ItemSpec{}, "", fmt.Errorf("当前房间内暂无在线存活玩家可接收道具")
		}
	}

	if slot := w.addBagItemLocked(target, inst); slot > 0 {
		w.pushLog(target.ID, "system", fmt.Sprintf("【管理员直发】获得图鉴原型「%s」[%s]（%s 效%d/耐%d），放入 %d 号位。",
			inst.Name, inst.TemplateID, inst.Kind, inst.Effect, inst.Stack, slot))
		return inst, fmt.Sprintf("bag:%d", slot), nil
	}
	if z := w.zones[target.MapID]; z != nil {
		gid := w.allocID()
		w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: inst, X: target.X, Y: target.Y, Tier: "ground"})
		w.pushLog(target.ID, "system", fmt.Sprintf("【管理员直发】因包裹已满，「%s」[%s] 已掉落在脚边。", inst.Name, inst.TemplateID))
		return inst, "ground", nil
	}
	return config.ItemSpec{}, "", fmt.Errorf("目标所在区域无效")
}

// AdminInspectSlot emits an in-game diagnostic dump of an equipment/bag item's runtime provenance.
func (w *SimWorld) AdminInspectSlot(actorID uint64, slot int) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok {
		return ""
	}
	var item *config.ItemSpec
	slotDesc := ""
	switch {
	case slot == 1:
		slotDesc = "equip:weapon"
		if a.Equipment != nil {
			item = a.Equipment["weapon"]
		}
	case slot >= -6 && slot <= -2:
		slotName := equipTargetSlotNames[slot]
		slotDesc = "equip:" + slotName
		if a.Equipment != nil {
			item = a.Equipment[slotName]
		}
	default:
		if ptr, has := w.bagSlotPtrLocked(a, slot); has {
			item = ptr
			slotDesc = fmt.Sprintf("bag:%d", slot)
		}
	}
	if item == nil || item.Name == "" {
		msg := fmt.Sprintf("【实例检视 %s】空槽位", slotDesc)
		w.pushLog(actorID, "system", msg)
		return msg
	}
	_ = item.Compile()
	msg := fmt.Sprintf("【实例检视 %s】TemplateID=%s | Origin=%s | CurName=%s | Kind=%s | Eff=%d | Stack=%d | Flags=%v | Enh=%d | Behavior=%s | Meta=%q",
		slotDesc, item.TemplateID, item.OriginName, item.Name, item.Kind, item.Effect, item.Stack, item.Flags, item.EnhanceLv, item.BehaviorID, item.Meta)
	w.pushLog(actorID, "system", msg)
	return msg
}

func (w *SimWorld) RespawnBots(requesterID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.resetMatchLocked(requesterID, true)
}

func (w *SimWorld) resetMatchLocked(requesterID uint64, logReset bool) {
	for id, a := range w.actors {
		if a.IsBot {
			delete(w.actors, id)
			continue
		}
		a.Alive = true
		a.HP = a.MaxHP
		a.SP = a.MaxSP
		a.TeamID = ""
		a.MapID = 0
		a.X, a.Y = MapCenter, MapCenter
		a.Injuries = ""
		a.Ailments = ""
		a.StunLeft = 0
		a.SlowLeft = 0
		a.TeleportActive = false
		a.TeleportLeft = 0
		a.Channel = ChannelState{}
		if a.Player != nil {
			a.Player.Eliminated = false
			a.Player.DamageDealt = 0
			a.Player.DamageTaken = 0
			a.Player.SurvivalSec = 0
			a.Player.BgmCombatTag = ""
			a.Player.BgmCombatLeft = 0
			a.Player.BgmEventBook = nil
			a.Player.BgmEventReason = ""
			a.Player.BgmEventLeft = 0
			a.Player.CustomVars = make(map[string]any)
		}
	}
	for _, z := range w.zones {
		z.Corpses = make(map[uint64]*Corpse)
		z.Items = make(map[uint64]*GroundItem)
		z.Traps = make(map[uint64]*Trap)
		z.ItemGrid.Clear()
		z.Mines = make(map[uint64]*Mine)
		z.Projectiles = make(map[uint64]*Projectile)
		w.stockZoneChestsLocked(z)
	}
	w.Match.Teams = make(map[string]string)
	w.Match.Vars = make(map[string]any)
	w.initMatchScheduleLocked()
	w.seedMapPoolsLocked(0)
	if w.Mode == "quick" {
		for _, a := range w.actors {
			if a.IsBot {
				continue
			}
			destMid := w.pickDefaultOpenSpawnMapLocked(0)
			a.MapID = destMid
			if dz := w.zones[destMid]; dz != nil {
				a.X, a.Y = w.FindOpenActorSpawn(dz)
			}
		}
	}
	w.recountPlayersLocked()
	w.spawnInitialWave()
	if logReset && requesterID != 0 {
		w.pushLog(requesterID, "system", fmt.Sprintf("已重置对局至 0禁 初始状态（初始 2 禁，天气：%s，全部宝箱与小兵已刷新）。", WeatherName(w.Match.WeatherID)))
	}
}

// Step advances authoritative simulation across all 11 map zones by 1/30s.
func (w *SimWorld) Step(tickNum uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.currentTick = tickNum
	w.SimTimeSec += Dt

	if w.Match.IsEnded() {
		return
	}

	// Process disconnect grace / 15-min lobby AFK kill timers before physics step.
	var expiredIDs []uint64
	for id, a := range w.actors {
		if a.IsBot || a.Player == nil || !a.Player.Disconnected {
			continue
		}
		a.Player.DisconnectLeftSec -= Dt
		if a.Player.DisconnectLeftSec <= 0 {
			expiredIDs = append(expiredIDs, id)
		}
	}
	for _, eid := range expiredIDs {
		if a, ok := w.actors[eid]; ok && a.Player != nil && a.Player.AwayInLobby {
			if a.Alive {
				a.HP = 0
				a.Alive = false
				a.Player.Eliminated = true
				w.spawnCorpseLocked(a)
				w.broadcastGlobalLog("broadcast", fmt.Sprintf("【挂机斩杀】「%s」长时间离线挂机（15分钟），已被系统强制处决！", a.Name))
			}
		}
		w.removePlayerLocked(eid)
		w.expiredActors = append(w.expiredActors, eid)
	}

	if w.Match.HackLeftSec > 0 {
		w.Match.HackLeftSec -= Dt
		if w.Match.HackLeftSec < 0 {
			w.Match.HackLeftSec = 0
		}
	}

	if w.Match.RestrictSec > 0 {
		w.Match.RestrictSec -= Dt
		if w.Match.RestrictSec <= 0 {
			w.advanceRestrictionStageLocked(true)
			if w.Match.IsEnded() {
				return
			}
		}
	}

	for _, z := range w.zones {
		z.Grid.Clear()
	}
	w.humanActors = w.humanActors[:0]
	for _, a := range w.actors {
		if a.Alive {
			if !a.IsBot {
				w.humanActors = append(w.humanActors, a)
			}
			if z := w.zones[a.MapID]; z != nil {
				z.Grid.Insert(a.ID, a.X, a.Y)
			}
		}
	}

	for _, a := range w.actors {
		w.tickCooldowns(a)
		if a.Player != nil {
			if a.Player.BgmEventLeft > 0 {
				a.Player.BgmEventLeft = math.Max(0, a.Player.BgmEventLeft-Dt)
				if a.Player.BgmEventLeft == 0 {
					a.Player.BgmEventBook = nil
					a.Player.BgmEventReason = ""
				}
			}
			if a.Player.BgmCombatLeft > 0 {
				a.Player.BgmCombatLeft = math.Max(0, a.Player.BgmCombatLeft-Dt)
				if a.Player.BgmCombatLeft == 0 || a.MapID != a.Player.BgmCombatMapID {
					a.Player.BgmCombatLeft = 0
					a.Player.BgmCombatTag = ""
				}
			}
		}
		if !a.Alive {
			continue
		}
		if a.Player != nil {
			a.Player.SurvivalSec += Dt
		}
		if a.IsBot {
			w.driveBot(a)
		}
	}

	for _, a := range w.actors {
		if !a.Alive {
			continue
		}
		if !a.IsBot && (len(a.InputQueue) > 0 || a.LastQueuedSeq > 0) {
			if len(a.InputQueue) > 0 {
				in := a.InputQueue[0]
				a.InputQueue = a.InputQueue[1:]
				in.ActionBit |= a.LastInput.ActionBit & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
				a.LastInput = in
				w.stepActor(a)
				a.ProcessedInputSeq = in.Seq
				a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack

				// Controlled catch-up when a >133ms TCP burst leaves >=4 queued ticks:
				// apply 1 extra movement step without double-ticking cooldowns/DoTs.
				if len(a.InputQueue) >= 4 {
					in2 := a.InputQueue[0]
					a.InputQueue = a.InputQueue[1:]
					w.stepCatchupMoveLocked(a, in2)
				}
			} else {
				holdIn := protocol.InputFrame{
					Seq:        a.LastInput.Seq,
					ClientTick: a.LastInput.ClientTick,
					AimYaw:     a.LastInput.AimYaw,
					AimDistM:   a.LastInput.AimDistM,
					ActionBit:  a.LastInput.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack),
				}
				a.LastInput = holdIn
				w.stepActor(a)
				a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack
			}
			continue
		}
		w.stepActor(a)
		a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack
	}

	for _, z := range w.zones {
		w.stepProjectiles(z)
		for _, m := range z.Mines {
			if m.ArmLeft > 0 {
				m.ArmLeft -= Dt
				if m.ArmLeft < 0 {
					m.ArmLeft = 0
				}
			}
		}
		w.stepPendingBlastsLocked(z)
		w.stepPendingBarragesLocked(z)
		w.decayFX(z)
		z.Grid.Clear()
	}
	for _, a := range w.actors {
		if a.Alive {
			if z := w.zones[a.MapID]; z != nil {
				z.Grid.Insert(a.ID, a.X, a.Y)
			}
		}
	}
	w.history.Record(tickNum, w.actors)
}

func (w *SimWorld) tickCooldowns(a *Actor) {
	dec := func(v *float64) {
		if *v > 0 {
			*v -= Dt
			if *v < 0 {
				*v = 0
			}
		}
	}
	dec(&a.MobilityCD)
	dec(&a.ActiveCD)
	dec(&a.AttackCD)
	dec(&a.SingCD)
	dec(&a.ComboResetT)
	if a.ComboResetT == 0 {
		a.ComboStep = 0
	}
	dec(&a.RevealedTimer)
	dec(&a.BushRevealLeft)
	dec(&a.DeflectLeft)
	dec(&a.StunLeft)
	dec(&a.SlowLeft)
	dec(&a.ShieldFlashLeft)
	dec(&a.FireSlowLeft)
	dec(&a.BrickChaseLeft)
	dec(&a.RecoilFXLeft)
	if a.RecoilFXLeft == 0 {
		a.RecoilFXKind = ""
	}
	dec(&a.IceheartCDLeft)
	for k, v := range a.SkillCDs {
		if v > Dt {
			a.SkillCDs[k] = v - Dt
		} else if v > 0 {
			delete(a.SkillCDs, k)
		}
	}
	for k, v := range a.BuffTimers {
		if v > Dt {
			a.BuffTimers[k] = v - Dt
		} else if v > 0 {
			delete(a.BuffTimers, k)
		}
	}
	if a.Player != nil {
		dec(&a.Player.TrapImmuneLeft)
		if a.Player.RadarLeftSec > 0 {
			a.Player.RadarLeftSec -= Dt
			if a.Player.RadarLeftSec <= 0 {
				a.Player.RadarLeftSec = 0
				a.Player.RadarMarkers = nil
			}
		}
	}
	a.LastDamagedAgo += Dt
	if a.ReloadLeft > 0 {
		a.ReloadLeft -= Dt
		if a.ReloadLeft <= 0 {
			a.ReloadLeft = 0
			w.completeReloadLocked(a)
		}
	}
	if a.Alive {
		st := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
		// Heal stance restores 1% MaxHP + 1% MaxSP per second ONLY when stationary and not recently damaged
		if st.PassiveRegenSec > 0 && a.CurrentSpeed < 0.05 && a.LastDamagedAgo >= 1.0 && (a.HP < a.MaxHP || a.SP < a.MaxSP) {
			a.HealRegenAccum += Dt
			for a.HealRegenAccum >= 1.0 {
				a.HealRegenAccum -= 1.0
				hpGain := maxInt(1, int(math.Round(float64(a.MaxHP)*0.01)))
				spGain := maxInt(1, int(math.Round(float64(a.MaxSP)*0.01)))
				a.HP = minInt(a.MaxHP, a.HP+hpGain)
				a.SP = minInt(a.MaxSP, a.SP+spGain)
			}
		} else {
			a.HealRegenAccum = 0
		}
		// Poison ('p') / Burn ('u') gentle DoT while alive
		if strings.Contains(a.Ailments, "p") || strings.Contains(a.Ailments, "u") {
			a.DotAccum += Dt
			if a.DotAccum >= 1.0 {
				a.DotAccum = 0
				if a.HP > 10 {
					a.HP -= 4
				}
			}
		}
	}
}

func (w *SimWorld) stepCatchupMoveLocked(a *Actor, in protocol.InputFrame) {
	if a == nil || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	edgeBits := (a.LastInput.ActionBit | in.ActionBit) & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
	a.LastInput.Seq = in.Seq
	a.LastInput.ClientTick = in.ClientTick
	a.LastInput.AimYaw = in.AimYaw
	a.LastInput.AimDistM = in.AimDistM
	a.LastInput.MoveX = in.MoveX
	a.LastInput.MoveY = in.MoveY
	a.LastInput.ActionBit = (in.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack)) | edgeBits
	a.ProcessedInputSeq = in.Seq

	if z == nil || a.StunLeft > 0 || a.StaggerLeft > 0 || (a.TeleportActive && a.TeleportLeft > 1.0) {
		return
	}
	if !a.IsCharging {
		a.AimYaw = in.AimYaw
	}
	if a.DashLeft > 0 || a.RollLeft > 0 || a.IsCharging {
		return
	}

	mx, my := normalizeVec(in.MoveX, in.MoveY)
	if mx == 0 && my == 0 {
		return
	}
	club := w.gd.ClubsByID[a.ClubID]
	stance := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	speedScale := a.SpeedMult
	if speedScale <= 0 {
		speedScale = 1.0
	}
	baseSpeed := w.gd.Clubs.BaseMoveSpeedMps * speedScale
	atkSpeedProf := w.weaponProfileForActor(a)
	if atkSpeedProf.MoveSpeedAdd != 0 {
		baseSpeed += atkSpeedProf.MoveSpeedAdd
	}
	if atkSpeedProf.MoveSpeedMult > 0 {
		baseSpeed *= atkSpeedProf.MoveSpeedMult
	}
	if strings.Contains(a.Injuries, "f") {
		baseSpeed *= 0.8
	}
	if a.SlowLeft > 0 || strings.Contains(a.Ailments, "i") {
		baseSpeed *= 0.65
	}
	if a.ReloadLeft > 0 {
		baseSpeed *= 0.70
	}
	if a.FireSlowLeft > 0 {
		baseSpeed *= 1.0 - 0.30*clampFloat(a.FireSlowLeft/0.50, 0, 1)
	}

	var spd float64
	switch {
	case a.PhaseWindup > 0:
		spd = baseSpeed * 0.45
	case a.PhaseLeft > 0 && club != nil:
		spd = club.Mobility.SpeedMps
	case a.IsSprinting && a.CurrentSpeed > 0.1:
		spd = a.CurrentSpeed
	case a.IsStealthing && club != nil:
		spd = club.Mobility.SpeedMps
	default:
		spd = baseSpeed * stance.MoveSpeedMult
		if a.AttackWindup > 0 {
			spd *= 0.45
		}
	}
	w.moveActorWithSlide(z, a, mx*spd*Dt, my*spd*Dt)
}

func (w *SimWorld) stepActor(a *Actor) {
	in := a.LastInput
	z := w.zones[a.MapID]
	if z == nil {
		return
	}

	// Handle 3s + 1s cross-map teleport state machine
	if a.TeleportActive {
		prevLeft := a.TeleportLeft
		a.TeleportLeft -= Dt
		if a.TeleportLeft <= 0 {
			a.TeleportLeft = 0
			a.TeleportActive = false
			if !a.IsBot {
				w.pushLog(a.ID, "system", "传送落地保护结束。")
			}
		} else if prevLeft > 3.0 {
			// Phase 1: 0~1s casting (interruptible by movement)
			if math.Hypot(in.MoveX, in.MoveY) > 0.1 {
				a.TeleportActive = false
				a.TeleportLeft = 0
				if !a.IsBot {
					w.pushLog(a.ID, "system", "移动打断了跨图传送施法！")
				}
			}
			a.CurrentSpeed = 0
			return
		} else if prevLeft > 2.0 && a.TeleportLeft <= 2.0 {
			// Entering Phase 3: 2~3s invulnerable materialization on target map -> clear all NPC aggro & pick safest spot
			w.clearAllNpcAggroLocked(a.ID)
			tz := w.zones[a.TeleportTargetID]
			if tz != nil {
				a.MapID = a.TeleportTargetID
				a.X, a.Y = w.findSafeTeleportSpawn(tz)
				z = tz
				if !a.IsBot {
					w.pushLog(a.ID, "system", fmt.Sprintf("已抵达「%s」，无敌实体化并获 1s 落地虚化保护（已清除全部敌方仇恨）！", tz.Meta.Name))
				}
			}
		}
		if a.TeleportLeft > 1.0 {
			// Casting, transition, and materializing lock movement & attacks
			a.CurrentSpeed = 0
			return
		}
		// Remaining 0..1s is ghost protection: movable, cannot attack
	}

	// Unified item/corpse/shop channeling tick & selective move/action interrupt
	if a.Channel.Active {
		moved := math.Hypot(in.MoveX, in.MoveY) > 0.1
		acted := (in.ActionBit & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap | protocol.ActionHoldAttack)) != 0
		if (a.Channel.MoveCancels && moved) || acted {
			lbl := a.Channel.Label
			wasMoveCancel := a.Channel.MoveCancels && moved && !acted
			a.Channel = ChannelState{}
			if !a.IsBot {
				if wasMoveCancel {
					w.pushLog(a.ID, "system", fmt.Sprintf("移动打断了 %s！", lbl))
				} else {
					w.pushLog(a.ID, "system", fmt.Sprintf("战斗动作打断了 %s！", lbl))
				}
			}
		} else {
			a.Channel.LeftSec -= Dt
			if a.Channel.LeftSec <= 0 {
				w.finishChannel(a)
			}
		}
	}

	club := w.gd.ClubsByID[a.ClubID]
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	stance := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	speedScale := a.SpeedMult
	if speedScale <= 0 {
		speedScale = 1.0
	}
	baseSpeed := w.gd.Clubs.BaseMoveSpeedMps * speedScale
	atkSpeedProf := w.weaponProfileForActor(a)
	if atkSpeedProf.MoveSpeedAdd != 0 {
		baseSpeed += atkSpeedProf.MoveSpeedAdd
	}
	if atkSpeedProf.MoveSpeedMult > 0 {
		baseSpeed *= atkSpeedProf.MoveSpeedMult
	}
	if strings.Contains(a.Injuries, "f") {
		baseSpeed *= 0.8
	}
	if a.SlowLeft > 0 || strings.Contains(a.Ailments, "i") {
		baseSpeed *= 0.65
	}
	if a.ReloadLeft > 0 {
		baseSpeed *= 0.70
	}
	a.IsSprinting = false
	a.CurrentSpeed = 0

	if a.StunLeft > 0 {
		a.IsCharging = false
		a.DashLeft = 0
		a.RollLeft = 0
		return
	}
	if a.StaggerLeft > 0 {
		a.StaggerLeft -= Dt
		if a.StaggerLeft < 0 {
			a.StaggerLeft = 0
		}
		return
	}

	if a.IsCharging {
		diff := normalizeAngle(in.AimYaw - a.AimYaw)
		maxTurn := 1.8 * Dt
		if diff > maxTurn {
			diff = maxTurn
		} else if diff < -maxTurn {
			diff = -maxTurn
		}
		a.AimYaw = normalizeAngle(a.AimYaw + diff)
	} else {
		a.AimYaw = in.AimYaw
	}

	if a.AttackWindup > 0 {
		a.AttackWindup -= Dt
		if a.AttackWindup <= 0 {
			a.AttackWindup = 0
			w.finishDelayedAttack(z, a)
		}
	}

	if a.PendingBurstHits > 0 && a.AttackWindup == 0 {
		a.BurstTimer -= Dt
		if a.BurstTimer <= 0 {
			a.PendingBurstHits--
			burstProf := w.weaponProfileForActor(a)
			interval := burstProf.BurstIntervalSec
			if interval <= 0 {
				interval = 0.08
			}
			a.BurstTimer = interval
			w.fireBurstFollowupLocked(z, a)
		}
	}

	ghostLocked := a.TeleportActive && a.TeleportLeft <= 1.0
	phaseLocked := a.PhaseLeft > 0 || a.PhaseWindup > 0
	actionLocked := ghostLocked || phaseLocked

	if !actionLocked {
		holdingAtk := (in.ActionBit & protocol.ActionHoldAttack) != 0
		atkProf := w.weaponProfileForActor(a)
		hitRatio := w.ComputeHitRatio(a, "WC")
		profWC := w.gd.Weapons.Profiles["WC"]
		maxR := profWC.RangeM
		if matched && a.ClubID == 3 {
			if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
				maxR *= 1.0 + 0.05*float64(lv)
			}
		}
		if a.ClubID == 3 && !a.IsBot {
			dist := in.AimDistM
			if dist < 1.8 {
				dist = 1.8
			} else if dist > maxR {
				dist = maxR
			}
			_ = dist
		}
		if wepKey == "WC" && atkProf.ReverseAim && !a.IsBot {
			a.IsAtkCharging = false
			a.AtkChargeElapsed = 0
			dist := in.AimDistM
			if dist < 1.8 {
				dist = 1.8
			} else if dist > maxR {
				dist = maxR
			}
			a.AimDistM = dist
			if holdingAtk && a.AttackCD == 0 && !a.IsCharging {
				a.IsAimingThrow = true
			} else if a.WasHoldingAttack && !holdingAtk && a.AttackCD == 0 && !a.IsCharging {
				a.IsAimingThrow = false
				if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
					a.SprintAccel = 0
					a.MobilityCD = club.Mobility.CooldownSec
				}
				if a.IsStealthing {
					a.IsStealthing = false
					a.RevealedTimer = 1.0
				}
				w.markBushAttackRevealLocked(z, a)
				w.releaseGuidedThrow(z, a, dist)
			} else if !holdingAtk {
				a.IsAimingThrow = false
			}
		} else if atkProf.ChargeMaxSec > 0 && !a.IsBot {
			a.IsAimingThrow = false
			if holdingAtk && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging {
				a.IsAtkCharging = true
				a.AtkChargeElapsed = math.Min(atkProf.ChargeMaxSec, a.AtkChargeElapsed+Dt)
			} else if a.IsAtkCharging && !holdingAtk && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging {
				ratio := clampFloat(a.AtkChargeElapsed/atkProf.ChargeMaxSec, 0, 1)
				a.IsAtkCharging = false
				a.AtkChargeElapsed = 0
				if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
					a.SprintAccel = 0
					a.MobilityCD = club.Mobility.CooldownSec
				}
				if a.IsStealthing {
					a.IsStealthing = false
					a.RevealedTimer = 1.0
				}
				w.markBushAttackRevealLocked(z, a)
				w.triggerWPChargeAttackLocked(z, a, atkProf, ratio, false)
			} else if !holdingAtk || a.AttackCD > 0 || a.IsCharging {
				a.IsAtkCharging = false
				a.AtkChargeElapsed = 0
			}
		} else {
			a.IsAimingThrow = false
			a.IsAtkCharging = false
			a.AtkChargeElapsed = 0
		}
		_ = hitRatio
		a.WasHoldingAttack = holdingAtk

		if !ghostLocked {
			if (in.ActionBit&protocol.ActionMobilityTap) != 0 && a.IsCharging && a.ChargeElapsed >= 0.1 {
				a.IsCharging = false
				a.ChargeElapsed = 0
				a.StaggerLeft = club.Mobility.StaggerSec
				return
			}
			if (in.ActionBit&protocol.ActionMobilityTap) != 0 && a.MobilityCD == 0 && !a.IsCharging && a.DashLeft == 0 && a.RollLeft == 0 && a.PhaseWindup == 0 && a.PhaseLeft == 0 {
				if !matched {
					if !a.IsBot {
						w.pushLog(a.ID, "system", fmt.Sprintf("当前武器（%s）与社团「%s」（%s）不匹配，社团专属位移与特殊技能已禁用！", WeaponKeyLabel(wepKey), club.Name, WeaponKeyLabel(club.PrimaryWeaponKey)))
					}
				} else {
					w.startMobility(a, club, in)
				}
			}
		}

		suppressTapForCharge := (wepKey == "WC" || atkProf.ChargeMaxSec > 0) && (holdingAtk || a.IsAtkCharging || a.IsAimingThrow)
		if (in.ActionBit&protocol.ActionAttack) != 0 && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging && !suppressTapForCharge {
			if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
				a.SprintAccel = 0
				a.MobilityCD = club.Mobility.CooldownSec
			}
			if a.IsStealthing {
				a.IsStealthing = false
				a.RevealedTimer = 1.0
			}
			w.markBushAttackRevealLocked(z, a)
			w.triggerAttack(z, a)
			if a.IsBot && a.AttackCD > 0 {
				a.AttackCD /= npcAttackSpeedMult(a)
			}
		}
		if (in.ActionBit&protocol.ActionActive) != 0 && a.ActiveCD == 0 && !a.IsCharging {
			if !matched {
				if !a.IsBot {
					w.pushLog(a.ID, "system", fmt.Sprintf("当前武器（%s）与社团「%s」（%s）不匹配，无法发动社团特殊技能「%s」！", WeaponKeyLabel(wepKey), club.Name, WeaponKeyLabel(club.PrimaryWeaponKey), club.Active.Name))
				}
			} else {
				if a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
					a.SprintAccel = 0
					a.MobilityCD = club.Mobility.CooldownSec
				}
				if a.IsStealthing {
					a.IsStealthing = false
					a.RevealedTimer = 1.0
				}
				w.markBushAttackRevealLocked(z, a)
				w.triggerActive(z, a, club)
			}
		}
	} else {
		a.IsAimingThrow = false
		a.WasHoldingAttack = false
	}

	if a.FireSlowLeft > 0 {
		baseSpeed *= 1.0 - 0.30*clampFloat(a.FireSlowLeft/0.50, 0, 1)
	}

	var vx, vy float64
	mx, my := normalizeVec(in.MoveX, in.MoveY)
	if a.IsBot {
		if mag := math.Hypot(in.MoveX, in.MoveY); mag > 1e-6 && mag < 1.0 {
			mx, my = in.MoveX, in.MoveY
		}
	}

	switch {
	case a.DashLeft > 0:
		stepT := math.Min(a.DashLeft, Dt)
		vx = a.DashVX * (stepT / Dt)
		vy = a.DashVY * (stepT / Dt)
		a.DashLeft -= Dt
		if a.DashLeft < 1e-6 {
			a.DashLeft = 0
		}

	case a.RollLeft > 0:
		stepT := math.Min(a.RollLeft, Dt)
		vx = a.RollVX * (stepT / Dt)
		vy = a.RollVY * (stepT / Dt)
		a.RollLeft -= Dt
		if a.RollLeft < 1e-6 {
			a.RollLeft = 0
		}

	case a.IsCharging:
		a.ChargeElapsed += Dt
		accel := club.Mobility.AccelSec
		ratio := math.Min(1.0, a.ChargeElapsed/accel)
		mobMax := club.Mobility.SpeedMps
		if a.IsBot {
			mobMax *= speedScale
		}
		curSpeed := baseSpeed + (mobMax-baseSpeed)*ratio
		vx = math.Cos(a.AimYaw) * curSpeed
		vy = math.Sin(a.AimYaw) * curSpeed
		for _, target := range w.actors {
			if target.ID == a.ID || !target.Alive || target.MapID != a.MapID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(a, target) {
				continue
			}
			if TorusDistSq(a.X, a.Y, target.X, target.Y, MapSize) <= (ActorRadius*2.2)*(ActorRadius*2.2) {
				w.ResolveCombatHit(a, target, CombatOpts{
					WeaponKey:   "WP",
					DmgMult:     1.25,
					SourceLabel: "冲撞",
				})
				if target.Alive {
					target.StunLeft = math.Max(target.StunLeft, 1.0)
					if !target.IsBot {
						w.pushLog(target.ID, "combat", fmt.Sprintf("被「%s」的冲撞撞个正着，陷入眩晕 1.0s！", a.Name))
					}
					if !a.IsBot {
						w.pushLog(a.ID, "combat", fmt.Sprintf("冲撞命中「%s」并造成眩晕 1.0s！", target.Name))
					}
				}
				a.IsCharging = false
				a.ChargeElapsed = 0
				a.StaggerLeft = club.Mobility.StaggerSec
				break
			}
		}
		if a.IsCharging && a.ChargeElapsed >= club.Mobility.DurationSec-1e-6 {
			a.IsCharging = false
			a.ChargeElapsed = 0
			a.StaggerLeft = club.Mobility.StaggerSec
		}

	case a.PhaseWindup > 0:
		a.PhaseWindup -= Dt
		spd := baseSpeed * 0.45
		vx, vy = mx*spd, my*spd
		if a.PhaseWindup <= 1e-6 {
			a.PhaseWindup = 0
			a.PhaseLeft = club.Mobility.DurationSec
			a.AttackWindup = 0
			a.PendingBurstHits = 0
			a.BurstTimer = 0
			w.clearAllNpcAggroLocked(a.ID)
		}

	case a.PhaseLeft > 0:
		a.PhaseLeft -= Dt
		if a.PhaseLeft < 1e-6 {
			a.PhaseLeft = 0
		}
		spd := club.Mobility.SpeedMps
		if a.IsBot {
			spd *= speedScale
		}
		vx, vy = mx*spd, my*spd

	case matched && a.ClubID == 3 && (in.ActionBit&protocol.ActionHoldMobility) != 0 && !a.IsBot && a.MobilityCD == 0:
		a.IsSprinting = true
		a.SprintAccel = math.Min(club.Mobility.AccelSec, a.SprintAccel+Dt)
		ratio := a.SprintAccel / club.Mobility.AccelSec
		spd := baseSpeed + (club.Mobility.SpeedMps-baseSpeed)*ratio
		vx, vy = mx*spd, my*spd

	case matched && a.ClubID == 5 && (in.ActionBit&protocol.ActionHoldMobility) != 0 && !a.IsBot && a.RevealedTimer == 0:
		a.IsStealthing = true
		spd := club.Mobility.SpeedMps
		vx, vy = mx*spd, my*spd

	default:
		if a.ClubID == 3 {
			a.SprintAccel = math.Max(0, a.SprintAccel-Dt*2)
		}
		a.IsStealthing = false
		spd := baseSpeed * stance.MoveSpeedMult
		if a.IsBot {
			spd = baseSpeed
		}
		if a.AttackWindup > 0 {
			spd *= 0.45
		}
		vx, vy = mx*spd, my*spd
	}

	a.CurrentSpeed = math.Hypot(vx, vy)
	if a.CurrentSpeed < 0.05 {
		a.StationarySec += Dt
	} else {
		a.StationarySec = 0
	}
	if !a.IsBot && a.CurrentSpeed > 0.1 && (a.Injuries != "" || a.Ailments != "") {
		drainRate := 8.0
		if strings.ContainsAny(a.Injuries, "f") || strings.ContainsAny(a.Ailments, "ei") {
			drainRate += 4.0
		}
		a.StaminaMoveAccum += Dt * drainRate
		for a.StaminaMoveAccum >= 1.0 {
			a.StaminaMoveAccum -= 1.0
			if a.SP > 0 {
				a.SP--
			} else if a.HP > 2 {
				a.HP--
			}
		}
	} else {
		a.StaminaMoveAccum = 0
	}
	w.moveActorWithSlide(z, a, vx*Dt, vy*Dt)
	w.stepActiveSwingsLocked(z, a)
	w.stepTrapsLocked(a, z)

	if a.IsStealthing {
		detR := club.Mobility.DetectRadiusM
		for _, other := range w.actors {
			if other.ID == a.ID || !other.Alive || other.MapID != a.MapID {
				continue
			}
			if TorusDistSq(a.X, a.Y, other.X, other.Y, MapSize) <= detR*detR {
				a.IsStealthing = false
				a.RevealedTimer = 0.6
				break
			}
		}
	}
}

func (w *SimWorld) startMobility(a *Actor, club *config.ClubSpec, in protocol.InputFrame) {
	mob := club.Mobility
	if !a.IsBot && mob.StaminaCost > 0 {
		if a.SP < mob.StaminaCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法发动「%s」！", mob.StaminaCost, mob.Name))
			return
		}
		a.SP -= mob.StaminaCost
	}
	dx, dy := normalizeVec(in.MoveX, in.MoveY)
	if dx == 0 && dy == 0 {
		dx, dy = math.Cos(a.AimYaw), math.Sin(a.AimYaw)
	}
	lvl := a.SkillLevels[mob.ID]
	scale := 1.0 + 0.08*float64(lvl)
	if a.IsBot && a.SpeedMult > 0 {
		scale *= a.SpeedMult
	}
	switch mob.Type {
	case "dash":
		a.DashLeft = mob.DurationSec
		spd := (mob.DistanceM * scale) / mob.DurationSec
		a.DashVX, a.DashVY = dx*spd, dy*spd
		a.MobilityCD = mob.CooldownSec
	case "charge":
		a.IsCharging = true
		a.ChargeElapsed = 0
		a.MobilityCD = mob.CooldownSec
	case "phase_float":
		a.PhaseWindup = mob.WindupSec
		a.MobilityCD = mob.CooldownSec
	case "roll":
		a.RollLeft = mob.DurationSec
		spd := (mob.DistanceM * scale) / mob.DurationSec
		a.RollVX, a.RollVY = dx*spd, dy*spd
		a.MobilityCD = mob.CooldownSec
	}
}

func (w *SimWorld) spendAttackStaminaLocked(a *Actor, wepKey string, prof config.WeaponActionSpec, matched bool) (fatigueMult float64, wfSpFactor float64) {
	fatigueMult = 1.0
	wfSpFactor = 1.0
	if a == nil {
		return fatigueMult, wfSpFactor
	}
	if wepKey == "WF" {
		if a.IsBot {
			return 1.0, 0.5
		}
		wepe := 0
		if wep := a.Equipment["weapon"]; wep != nil {
			wepe = wep.Effect
		}
		if wepe <= 0 {
			wepe = 50
		}
		ratio := 0.25
		if matched && a.ClubID == 9 {
			spiritLv := clampInt(a.SkillLevels["c9_spirit"], 0, 3)
			spLoss := []float64{0.40, 0.50, 0.60, 0.70}[spiritLv]
			ratio *= (1.0 - spLoss)
		}
		spMax := maxInt(1, int(math.Round(float64(wepe)*ratio)))
		avail := maxInt(0, a.SP-1)
		paid := minInt(avail, spMax)
		a.SP -= paid
		return 1.0, 0.5 + 0.5*(float64(paid)/float64(spMax))
	}
	cost := prof.StaminaCost
	if !a.IsBot && cost > 0 {
		if a.SP >= cost {
			a.SP -= cost
		} else {
			a.SP = 0
			fatigueMult = 0.55
		}
	}
	return fatigueMult, wfSpFactor
}

func (w *SimWorld) maybeQueueMultiHitLocked(a *Actor, wepKey string) {
	if a == nil || a.PendingBurstHits > 0 {
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil {
		return
	}
	prof := w.weaponProfileForActor(a)
	if !hasFlagToken(wep.Flags, "r") {
		return
	}
	pk := profKeyForWeapon(wepKey)
	skill := a.Proficiencies[pk]
	total := 2 + skill/200
	if total > 6 {
		total = 6
	}
	extra := total - 1
	if (wepKey == "WG" || wepKey == "WJ") && extra > a.MagAmmo {
		extra = a.MagAmmo
	}
	if (wepKey == "WF" || wepKey == "WC") && wep.Stack > 0 && extra > wep.Stack {
		extra = wep.Stack
	}
	if extra > 0 {
		interval := prof.BurstIntervalSec
		if interval <= 0 {
			interval = 0.08
		}
		a.PendingBurstHits = extra
		a.BurstTimer = interval
		a.BurstAimYaw = a.AimYaw
		a.BurstWepKey = wepKey
		a.BurstDelivery = prof.Delivery
		a.BurstWepClass = prof.WeaponClass
		a.BurstRangeM = a.AimDistM
	}
}

func (w *SimWorld) gunSkillModifiersLocked(a *Actor, armedSkill string) (spreadMult, rangeBonus, speedMult float64, pierceObs bool, pierceTargets int) {
	spreadMult = 1.0
	speedMult = 1.0
	if a != nil && a.ClubID == 4 {
		if slv := clampInt(a.SkillLevels["c4_stable"], 0, 6); slv > 0 {
			spreadMult = 1.0 - 0.5*(float64(slv)/6.0)
			rangeBonus += 0.3 * float64(slv)
		}
	}
	switch armedSkill {
	case "c4_aiming":
		spreadMult = 0
		speedMult = 1.35
	case "c4_sniper":
		spreadMult = 0
		rangeBonus += 4.0
		speedMult = 1.8
		pierceObs = true
		pierceTargets = 3
	}
	return spreadMult, rangeBonus, speedMult, pierceObs, pierceTargets
}

func (w *SimWorld) computeGunSpreadDegLocked(a *Actor, wepKey string, prof config.WeaponActionSpec, armedSkill string) (spreadDeg, maxSpreadDeg float64) {
	if wepKey != "WG" && wepKey != "WJ" {
		return 0, 0
	}
	spreadMult, _, _, _, _ := w.gunSkillModifiersLocked(a, armedSkill)
	baseSkillMult := 1.0
	if a != nil && a.ClubID == 4 {
		if slv := clampInt(a.SkillLevels["c4_stable"], 0, 6); slv > 0 {
			baseSkillMult = 1.0 - 0.5*(float64(slv)/6.0)
		}
	}
	profVal := 0
	if a != nil && a.Proficiencies != nil {
		profVal = a.Proficiencies[profKeyForWeapon(wepKey)]
	}
	profFactor := math.Max(0.14, 1.0/(1.0+float64(profVal)/250.0))

	stationarySec := 0.0
	if a != nil {
		stationarySec = a.StationarySec
	}
	isHeavy := wepKey == "WJ" || prof.WeaponClass == "wj_heavy"
	if isHeavy {
		maxSpreadDeg = 34.0 * profFactor * baseSkillMult
		if spreadMult == 0 {
			return 0, maxSpreadDeg
		}
		focusFrac := clampFloat(stationarySec/1.0, 0, 1)
		spreadDeg = maxSpreadDeg * (1.0 - focusFrac)
		return spreadDeg, maxSpreadDeg
	}

	maxSpreadDeg = 20.0 * profFactor * baseSkillMult
	if spreadMult == 0 {
		return 0, maxSpreadDeg
	}
	standFrac := clampFloat(stationarySec/0.45, 0, 1)
	spreadDeg = maxSpreadDeg * (1.0 - 0.25*standFrac)
	return spreadDeg, maxSpreadDeg
}

func (w *SimWorld) rollGunAimYawLocked(a *Actor, wepKey string, prof config.WeaponActionSpec, armedSkill string) float64 {
	if a == nil {
		return 0
	}
	spreadDeg, _ := w.computeGunSpreadDegLocked(a, wepKey, prof, armedSkill)
	if spreadDeg <= 0 {
		return a.AimYaw
	}
	spreadRad := spreadDeg * math.Pi / 180.0
	return normalizeAngle(a.AimYaw + (w.rng.Float64()-0.5)*spreadRad)
}

func (w *SimWorld) fireBurstFollowupLocked(z *MapZone, a *Actor) {
	wepKey := a.BurstWepKey
	if wepKey == "" {
		wepKey = w.equippedWeaponKey(a)
	}
	if w.equippedWeaponKey(a) != wepKey {
		a.PendingBurstHits = 0
		return
	}
	prof := w.weaponProfileForActor(a)
	if prof.WeaponClass == "" {
		if p, ok := w.gd.Weapons.Profiles[wepKey]; ok {
			prof = p
		} else {
			return
		}
	}
	hitRatio := w.ComputeHitRatio(a, wepKey)
	switch wepKey {
	case "WK", "WP", "WN":
		a.FireSlowLeft = 0.50
		rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
		arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
		shape := "sector"
		if prof.Delivery == "melee_rect" {
			shape = "rect"
		}
		w.performMeleeGeometryLocked(z, a, shape, wepKey, prof.WeaponClass, "", 0, rngM, prof.WidthM, arcDeg, CombatOpts{
			WeaponKey:      wepKey,
			DmgMult:        0.78,
			SourceLabel:    "连击追击",
			AllowMeleeWear: wepKey == "WK" || wepKey == "WP",
			SkipMultiHit:   true,
		}, 0)
		if n := len(z.Slashes); n > 0 {
			z.Slashes[n-1].ComboStep = ((a.ComboStep + a.PendingBurstHits) % 3) + 1
		}
	case "WF":
		a.FireSlowLeft = 0.50
		matched := w.isClubWeaponMatched(a)
		fatigueMult := 1.0
		if matched && a.SP < 5 {
			fatigueMult = 0.55
		}
		w.deliverWFAttackLocked(z, a, prof, hitRatio, 0.72*fatigueMult, 0.85, a.BurstArmedSkill, true)
		w.consumeWeaponStackOnAttackLocked(a)
	case "WG", "WJ":
		w.syncActorGunStateLocked(a)
		if a.MagAmmo <= 0 || a.ReloadLeft > 0 {
			a.PendingBurstHits = 0
			return
		}
		w.consumeGunAmmoLocked(a, 1)
		a.FireSlowLeft = 0.50
		fatigueMult := 1.0
		if !a.IsBot && prof.StaminaCost > 0 && a.SP < prof.StaminaCost {
			fatigueMult = 0.55
		}
		_, rangeBonus, _, _, _ := w.gunSkillModifiersLocked(a, a.BurstArmedSkill)
		origYaw := a.AimYaw
		a.AimYaw = w.rollGunAimYawLocked(a, wepKey, prof, a.BurstArmedSkill)
		w.deliverGunSubclassLocked(z, a, prof, wepKey, 0.75*fatigueMult, prof.RangeM+rangeBonus, a.BurstArmedSkill, true)
		a.AimYaw = origYaw
		rule := gunAmmoRuleForItem(a.Equipment["weapon"])
		if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, a.Equipment["weapon"]) >= 0) {
			w.startReloadLocked(a, -1)
		}
	case "WC":
		a.FireSlowLeft = 0.50
		throwYaw := a.BurstAimYaw
		dist := a.BurstRangeM
		if dist < 1.8 {
			dist = a.LastInput.AimDistM
		}
		if dist < 1.8 {
			dist = 5.5
		} else if dist > prof.RangeM {
			dist = prof.RangeM
		}
		rad := prof.BlastRadiusM
		if rad <= 0 {
			rad = 1.4
		}
		homing := 0.0
		if w.isClubWeaponMatched(a) {
			homing = prof.HomingDegPerS
		}
		if prof.Delivery == "proj_reverse_lob" {
			scale := prof.LobScale
			if scale <= 0 {
				scale = 2.0
			}
			scaled := clampFloat(dist*scale, 1.8, prof.RangeM)
			w.markBushAttackRevealLocked(z, a)
			w.spawnLobbedProjectileEx(z, a, throwYaw, prof.ProjectileMps, scaled, rad, "WC", 0.75, homing, a.BurstArmedSkill)
		} else {
			sx := WrapCoord(a.X+math.Cos(throwYaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(throwYaw)*(ActorRadius+0.25), MapSize)
			w.markBushAttackRevealLocked(z, a)
			w.spawnStyledProjectileLocked(z, a, "thrown", sx, sy, throwYaw, prof.ProjectileMps, prof.RangeM, math.Max(0.40, prof.WidthM*0.5), "WC", 0.75, 0, 1.0, a.BurstArmedSkill, "thrown", "", "", "#fde047", nil, true, 0, nil)
		}
		w.consumeWeaponStackOnAttackLocked(a)
	}
}

func (w *SimWorld) triggerAttack(z *MapZone, a *Actor) {
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	prof := w.weaponProfileForActor(a)
	hitRatio := w.ComputeHitRatio(a, wepKey)
	armedSkill := w.consumeArmedSkillLocked(a)

	switch wepKey {
	case "WK":
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		mult := 1.0 * fatigueMult
		if matched {
			a.ComboStep = (a.ComboStep % 3) + 1
			a.ComboResetT = 0.9
			if a.ComboStep == 3 {
				mult *= 1.45
			}
		} else {
			a.ComboStep = 0
			a.ComboResetT = 0
		}
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		a.FireSlowLeft = 0.50
		rangeMult := 1.0
		if matched && a.ClubID == 2 {
			rBonus, _, _, _ := calcClub2IntuitVars(a.SkillLevels["c2_intuit"])
			rangeMult += rBonus
		}
		rngM := prof.RangeM * (0.80 + 0.20*hitRatio) * rangeMult
		arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio) * rangeMult
		if prof.ArcDeg >= 179 {
			arcDeg = prof.ArcDeg * rangeMult
		}
		shape := "sector"
		if prof.Delivery == "melee_rect" {
			shape = "rect"
		}
		w.performMeleeGeometryLocked(z, a, shape, "WK", prof.WeaponClass, "", 0, rngM, prof.WidthM, arcDeg, CombatOpts{
			WeaponKey:      "WK",
			DmgMult:        mult,
			SourceLabel:    "斩击",
			AllowMeleeWear: true,
			ArmedSkill:     armedSkill,
		}, 0)
		w.maybeQueueMultiHitLocked(a, wepKey)
	case "WP", "WN":
		if wepKey == "WP" && prof.ChargeMaxSec > 0 && !a.IsBot {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill
			}
			w.triggerWPChargeAttackLocked(z, a, prof, 0, true)
			return
		}
		a.AttackCD = (prof.WindupSec+prof.RecoverySec)/hitRatio + 0.05
		a.AttackWindup = prof.WindupSec / hitRatio
		a.PendingAtkCmd = "attack"
		a.PendingAtkSkill = armedSkill
		if armedSkill == "c1_stalk" && a.DashLeft == 0 {
			a.DashLeft = 0.14
			a.DashVX = math.Cos(a.AimYaw) * 8.5
			a.DashVY = math.Sin(a.AimYaw) * 8.5
		}
	case "WF": // WF: Parameterized spirit barrage wave or fallback WF_wave
		fatigueMult, wfSpFactor := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		a.FireSlowLeft = 0.50
		if matched && a.ClubID == 9 && a.SP < int(prof.StaminaCost) {
			fatigueMult = 0.65
		}
		w.deliverWFAttackLocked(z, a, prof, hitRatio, fatigueMult, wfSpFactor, armedSkill, false)
		w.consumeWeaponStackOnAttackLocked(a)
		a.BurstArmedSkill = armedSkill
		w.maybeQueueMultiHitLocked(a, wepKey)
	case "WC": // WC: Guided lobbed throw (release distance)
		maxR := prof.RangeM
		if matched && a.ClubID == 3 {
			if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
				maxR *= 1.0 + 0.05*float64(lv)
			}
		}
		dist := a.LastInput.AimDistM
		if dist <= 0 {
			dist = 7.5
		}
		if dist < 1.8 {
			dist = 1.8
		} else if dist > maxR {
			dist = maxR
		}
		w.releaseGuidedThrowWithSkill(z, a, dist, armedSkill)
	case "WG", "WJ": // WG/WJ: Weapon Stack as live ammo + original GB/GBr/GBi/GBe/GBh caps & 'o' unreloadable + gun-butt melee
		w.syncActorGunStateLocked(a)
		wep := a.Equipment["weapon"]
		rule := gunAmmoRuleForItem(wep)
		if a.ReloadLeft > 0 {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill // preserve armed skill if interrupted by reload check
			}
			return
		}
		if a.MagAmmo <= 0 {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill
			}
			if !a.IsBot && (!rule.CanReload || w.findCompatibleAmmoSlot(a, wep) < 0) {
				a.AttackCD = 0.48
				a.FireSlowLeft = 0.50
				if a.SP >= 6 {
					a.SP -= 6
				}
				w.performMeleeGeometryLocked(z, a, "sector", "gunbutt", prof.WeaponClass, "", 0, 1.8, 0, 95, CombatOpts{
					WeaponKey:   "WP",
					IsGunButt:   true,
					DmgMult:     1.0,
					SourceLabel: "枪托近战",
				}, 0)
				w.gunButtWearLocked(a)
				return
			}
			w.startReloadLocked(a, -1)
			return
		}
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		w.consumeGunAmmoLocked(a, 1)
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		a.FireSlowLeft = 0.50
		shotYaw := w.rollGunAimYawLocked(a, wepKey, prof, armedSkill)
		_, rangeBonus, speedMult, pierceObs, pierceTargets := w.gunSkillModifiersLocked(a, armedSkill)
		effRange := prof.RangeM + rangeBonus
		effSpeed := prof.ProjectileMps * speedMult
		if prof.Delivery != "" && prof.Delivery != "proj_flat" {
			origYaw := a.AimYaw
			a.AimYaw = shotYaw
			w.deliverGunSubclassLocked(z, a, prof, wepKey, fatigueMult, effRange, armedSkill, false)
			a.AimYaw = origYaw
			a.BurstArmedSkill = armedSkill
			w.maybeQueueMultiHitLocked(a, wepKey)
			if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, wep) >= 0) {
				w.startReloadLocked(a, -1)
			}
			return
		}
		opts := CombatOpts{
			WeaponKey:   wepKey,
			DmgMult:     fatigueMult,
			SourceLabel: "射击",
			ArmedSkill:  armedSkill,
		}
		if pierceTargets > 0 || !w.tryLagCompBulletHit(z, a, shotYaw, effSpeed, effRange, opts) {
			w.spawnProjectileEx(z, a, "bullet", shotYaw, effSpeed, effRange, wepKey, fatigueMult, 0, 0, "", 0, armedSkill, pierceObs, pierceTargets)
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 1.8})
		a.BurstArmedSkill = armedSkill
		w.maybeQueueMultiHitLocked(a, wepKey)
		if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, wep) >= 0) {
			w.startReloadLocked(a, -1)
		}
	case "WD":
		deployed := 0
		for _, m := range z.Mines {
			if m.OwnerID == a.ID {
				deployed++
			}
		}
		maxCap := w.maxDeployedMines(a)
		if deployed >= maxCap {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill
			}
			a.AttackCD = 0.25
			if !a.IsBot {
				if !matched {
					w.pushLog(a.ID, "combat", fmt.Sprintf("非爆系社团仅可同时部署基础上限 %d 枚爆炸物，请按 E 或右键引爆后再部署。", maxCap))
				} else {
					w.pushLog(a.ID, "combat", fmt.Sprintf("已达当前最大爆炸物部署上限 (%d/%d 枚)，请按 E 或右键引爆或前往技能树升级「爆弹扩展」。", deployed, maxCap))
				}
			}
			return
		}
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		fuse := prof.FuseDelaySec / (0.70 + 0.30*hitRatio)
		rad := prof.BlastRadiusM * (0.75 + 0.25*hitRatio)
		highEx := armedSkill == "c5_higheg"
		doubleBlast := armedSkill == "c5_double"
		sneakBonus := 0.0
		if a.ClubID == 5 && (a.IsStealthing || a.RevealedTimer > 0 || actorInSmokeOrBush(z, a)) {
			if slv := clampInt(a.SkillLevels["c5_sneak"], 0, 5); slv > 0 {
				sneakBonus = 0.05 * float64(slv)
			}
		}
		wep := a.Equipment["weapon"]
		elemEx := primaryElemForItem(wep, "")
		burstWaves := 1
		if wep != nil && hasFlagToken(wep.Flags, "r") {
			burstWaves = clampInt(2+a.Proficiencies["WD"]/250, 2, 3)
		}
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		mid := w.allocID()
		z.Mines[mid] = &Mine{
			ID:            mid,
			OwnerID:       a.ID,
			WeaponKey:     "WD",
			DmgMult:       1.65 * fatigueMult,
			X:             a.X,
			Y:             a.Y,
			ArmLeft:       fuse,
			ArmTotal:      fuse,
			RadiusM:       rad,
			Damage:        180,
			HighExplosive: highEx,
			DoubleBlast:   doubleBlast,
			StealthBonus:  sneakBonus,
			ElemEx:        elemEx,
			BurstWaves:    burstWaves,
		}
		w.consumeWeaponStackOnAttackLocked(a)
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("已埋设遥控爆炸物 (%d/%d)，%.1fs 后进入可起爆状态（按右键或 E 同步起爆）。", deployed+1, maxCap, fuse))
		}
	}
}

func (w *SimWorld) triggerActive(z *MapZone, a *Actor, club *config.ClubSpec) {
	if !a.IsBot && club.Active.StaminaCost > 0 {
		if a.SP < club.Active.StaminaCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法发动「%s」！", club.Active.StaminaCost, club.Active.Name))
			return
		}
		a.SP -= club.Active.StaminaCost
	}
	prof := w.gd.Weapons.Profiles[club.PrimaryWeaponKey]
	hitRatio := w.ComputeHitRatio(a, club.PrimaryWeaponKey)
	a.ActiveCD = club.Active.CooldownSec

	switch a.ClubID {
	case 2:
		_, _, _, deflectBonus := calcClub2IntuitVars(a.SkillLevels["c2_intuit"])
		dur := 0.65 + deflectBonus
		a.DeflectLeft = dur
		z.Slashes = append(z.Slashes, SlashFX{ID: w.allocID(), OwnerID: a.ID, Kind: "deflect", X: a.X, Y: a.Y, Yaw: a.AimYaw, RadiusM: 1.5, ArcDeg: 150, TTL: dur})
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("展开刀光偏折架势 (%.2fs)，可反弹正面来袭弹道！", dur))
		}
	case 1:
		a.AttackWindup = prof.WindupSec / hitRatio
		a.PendingAtkCmd = "stun"
		a.PendingAtkSkill = w.consumeArmedSkillLocked(a)
	case 9: // WF Active: Extended wide forward spirit wave
		_, wfFactor := w.spendAttackStaminaLocked(a, "WF", prof, true)
		armedSkill := w.consumeArmedSkillLocked(a)
		w.performMagicWave(z, a, prof.RangeM+1.8, 2.2, "WF_wave", CombatOpts{
			WeaponKey:   "WF",
			DmgMult:     1.15,
			TrueDmg:     24,
			WfSpFactor:  wfFactor,
			ExtraEx:     "i",
			SourceLabel: "灵波爆发",
			ArmedSkill:  armedSkill,
		}, 24, 2.5, "i")
	case 3: // WC Active: 3-way spread slower homing throw
		armedSkill := w.consumeArmedSkillLocked(a)
		spdMult := 1.0
		if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
			spdMult += 0.05 * float64(lv)
		}
		for _, off := range []float64{-0.26, 0, 0.26} {
			w.spawnLobbedProjectileEx(z, a, a.AimYaw+off, prof.ProjectileMps*spdMult, 8.5, prof.BlastRadiusM, "WC", 0.65, prof.HomingDegPerS*1.3, armedSkill)
		}
		w.consumeWeaponStackOnAttackLocked(a)
	case 4: // WG Active: Precision suppress shot (also uses weapon ammo)
		if a.ReloadLeft > 0 {
			a.ActiveCD = 0
			if !a.IsBot && club.Active.StaminaCost > 0 {
				a.SP = minInt(a.MaxSP, a.SP+club.Active.StaminaCost)
			}
			return
		}
		w.syncActorGunStateLocked(a)
		wepKey := w.equippedWeaponKey(a)
		wep := a.Equipment["weapon"]
		rule := gunAmmoRuleForItem(wep)
		if a.MagAmmo <= 0 {
			a.ActiveCD = 0
			if !a.IsBot && club.Active.StaminaCost > 0 {
				a.SP = minInt(a.MaxSP, a.SP+club.Active.StaminaCost)
			}
			if rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, wep) >= 0) {
				w.startReloadLocked(a, -1)
			} else if !a.IsBot {
				w.pushLog(a.ID, "combat", "当前枪械空仓且无匹配弹药，无法发动「精密压制」！")
			}
			return
		}
		w.consumeGunAmmoLocked(a, 1)
		a.FireSlowLeft = 0.50
		armedSkill := w.consumeArmedSkillLocked(a)
		rangeBonus := 0.0
		if slv := clampInt(a.SkillLevels["c4_stable"], 0, 6); slv > 0 {
			rangeBonus += 0.3 * float64(slv)
		}
		opts := CombatOpts{
			WeaponKey:   wepKey,
			DmgMult:     1.35,
			SourceLabel: "压制狙击",
			ArmedSkill:  armedSkill,
		}
		if !w.tryLagCompBulletHit(z, a, a.AimYaw, prof.ProjectileMps*1.25, prof.RangeM+4.0+rangeBonus, opts) {
			w.spawnProjectileEx(z, a, "bullet", a.AimYaw, prof.ProjectileMps*1.25, prof.RangeM+4.0+rangeBonus, wepKey, 1.35, 0, 0, "", 0, armedSkill, armedSkill == "c4_sniper", 0)
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 2.0})
		if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, wep) >= 0) {
			w.startReloadLocked(a, -1)
		}
	case 5:
		tx := WrapCoord(a.X+math.Cos(a.AimYaw)*2.5, MapSize)
		ty := WrapCoord(a.Y+math.Sin(a.AimYaw)*2.5, MapSize)
		z.Smokes = append(z.Smokes, SmokeCloud{
			ID: w.allocID(), X: tx, Y: ty, RadiusM: club.Active.SmokeRadiusM, TTL: club.Active.SmokeDurSec,
		})
		if !a.IsBot {
			w.pushLog(a.ID, "combat", "投掷烟雾弹，生成遮蔽视野的烟幕掩护。")
		}
	}
}

func (w *SimWorld) markBushAttackRevealLocked(z *MapZone, a *Actor) {
	if a == nil || z == nil {
		return
	}
	if actorInBush(z, a) {
		a.BushRevealLeft = math.Max(a.BushRevealLeft, 1.35)
	}
}

func (w *SimWorld) finishDelayedAttack(z *MapZone, a *Actor) {
	w.markBushAttackRevealLocked(z, a)
	a.FireSlowLeft = 0.50
	wepKey := w.equippedWeaponKey(a)
	if wepKey != "WN" {
		wepKey = "WP"
	}
	prof := w.weaponProfileForActor(a)
	fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, w.isClubWeaponMatched(a))
	hitRatio := w.ComputeHitRatio(a, wepKey)
	dmgMult := 1.25 * fatigueMult
	stun := 0.0
	srcLabel := "重击"
	isStun := a.PendingAtkCmd == "stun"
	if isStun {
		dmgMult *= 1.2
		stun = 1.2
		srcLabel = "重击破防"
	} else if wepKey == "WN" {
		a.ComboStep = (a.ComboStep + 1) % 2
	}
	armedSkill := a.PendingAtkSkill
	a.PendingAtkCmd = ""
	a.PendingAtkSkill = ""
	rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
	arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
	w.performMeleeGeometryLocked(z, a, "sector", wepKey, prof.WeaponClass, "", 0, rngM, prof.WidthM, arcDeg, CombatOpts{
		WeaponKey:      wepKey,
		DmgMult:        dmgMult,
		SourceLabel:    srcLabel,
		AllowMeleeWear: wepKey == "WP",
		ArmedSkill:     armedSkill,
	}, stun)
	if isStun && len(z.Slashes) > 0 {
		z.Slashes[len(z.Slashes)-1].ComboStep = 3
	}
	w.maybeQueueMultiHitLocked(a, wepKey)
}

func (w *SimWorld) attackerRewindTick(att *Actor) (uint64, uint64) {
	if att == nil || att.IsBot || att.LastInput.ClientTick == 0 || w.currentTick <= att.LastInput.ClientTick || w.history == nil {
		return 0, 0
	}
	delta := w.currentTick - att.LastInput.ClientTick
	if delta > MaxRewindTicks {
		delta = MaxRewindTicks
	}
	if w.currentTick <= delta {
		return 0, 0
	}
	return w.currentTick - delta, delta
}

func (w *SimWorld) resolveTargetPosForAttacker(z *MapZone, att, target *Actor) (float64, float64) {
	lookupTick, _ := w.attackerRewindTick(att)
	if lookupTick > 0 {
		if h, ok := w.history.Lookup(lookupTick, target.ID); ok && h.Alive && h.MapID == z.Meta.ID {
			return h.X, h.Y
		}
	}
	return target.X, target.Y
}

// tryLagCompBulletHit evaluates initial bullet travel along the lag-compensated window against rewound target positions.
func (w *SimWorld) tryLagCompBulletHit(z *MapZone, att *Actor, yaw, speed, rangeM float64, opts CombatOpts) bool {
	lookupTick, delta := w.attackerRewindTick(att)
	if lookupTick == 0 || speed <= 0 {
		return false
	}
	rewindDist := speed*float64(delta)*Dt + 1.5
	if rewindDist > rangeM {
		rewindDist = rangeM
	}
	sx := WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
	sy := WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
	dirX := math.Cos(yaw)
	dirY := math.Sin(yaw)

	var bestTarget *Actor
	bestProj := rewindDist + 999
	for _, target := range w.actors {
		if target.ID == att.ID || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || target.DeflectLeft > 0 || isTeleportInvuln(target) || areTeammates(att, target) {
			continue
		}
		h, ok := w.history.Lookup(lookupTick, target.ID)
		if !ok || !h.Alive || h.MapID != z.Meta.ID {
			continue
		}
		tr := h.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		if proj, hit := segmentCircleHitTorus(sx, sy, dirX, dirY, rewindDist, h.X, h.Y, tr+0.2); hit && proj < bestProj {
			bestProj = proj
			bestTarget = target
		}
	}
	if bestTarget == nil {
		return false
	}
	if segmentBlockedByObstacle(z, sx, sy, dirX, dirY, bestProj) {
		return false
	}
	w.ResolveCombatHit(att, bestTarget, opts)
	return true
}

func (w *SimWorld) performMeleeArc(z *MapZone, att *Actor, rangeM, arcDeg float64, slashKind string, opts CombatOpts) {
	w.performMeleeArcWithStun(z, att, rangeM, arcDeg, slashKind, opts, 0)
}

func (w *SimWorld) performMeleeArcWithStun(z *MapZone, att *Actor, rangeM, arcDeg float64, slashKind string, opts CombatOpts, stunSec float64) {
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: att.ID, Kind: slashKind, SubKind: w.weaponClassForActor(att), ComboStep: att.ComboStep, X: att.X, Y: att.Y, Yaw: att.AimYaw, RadiusM: rangeM, ArcDeg: arcDeg, TTL: 0.24,
	})
	sweep := ActiveMeleeSweep{
		ID:      w.allocID(),
		Kind:    slashKind,
		Yaw:     att.AimYaw,
		RangeM:  rangeM,
		ArcDeg:  arcDeg,
		Opts:    opts,
		StunSec: stunSec,
		TTL:     0.12,
		HitIDs:  make(map[uint64]bool),
	}
	w.evalMeleeSweepTickLocked(z, att, &sweep, true)
	att.ActiveSwings = append(att.ActiveSwings, sweep)
}

func (w *SimWorld) stepActiveSwingsLocked(z *MapZone, att *Actor) {
	if att == nil || len(att.ActiveSwings) == 0 || !att.Alive {
		return
	}
	keep := att.ActiveSwings[:0]
	for i := range att.ActiveSwings {
		sw := &att.ActiveSwings[i]
		sw.TTL -= Dt
		if sw.TTL <= 0 {
			continue
		}
		w.evalMeleeSweepTickLocked(z, att, sw, false)
		keep = append(keep, *sw)
	}
	att.ActiveSwings = keep
}

func (w *SimWorld) evalMeleeSweepTickLocked(z *MapZone, att *Actor, sw *ActiveMeleeSweep, useRewind bool) {
	if z == nil || att == nil || sw == nil {
		return
	}
	queryR := sw.RangeM + ActorRadius
	if useRewind {
		if rewindTick, _ := w.attackerRewindTick(att); rewindTick > 0 {
			queryR += 3.5
		}
	}
	candIDs := z.Grid.QueryRadius(att.X, att.Y, queryR)
	wearApplied := !sw.Opts.AllowMeleeWear
	for _, cid := range candIDs {
		if cid == att.ID || sw.HitIDs[cid] {
			continue
		}
		target := w.actors[cid]
		if target == nil || !target.Alive || target.MapID != att.MapID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(att, target) {
			continue
		}
		tr := target.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		hitNow := w.sweepHitsTarget(att, sw, target.X, target.Y, tr)
		if !hitNow && useRewind {
			rx, ry := w.resolveTargetPosForAttacker(z, att, target)
			if rx != target.X || ry != target.Y {
				hitNow = w.sweepHitsTarget(att, sw, rx, ry, tr)
			}
		}
		if hitNow && !segmentBlockedByBlastWall(z, att.X, att.Y, target.X, target.Y) {
			sw.HitIDs[cid] = true
			callOpts := sw.Opts
			if wearApplied {
				callOpts.AllowMeleeWear = false
			}
			wearApplied = true
			w.ResolveCombatHit(att, target, callOpts)
			if sw.StunSec > 0 && target.Alive {
				target.StunLeft = math.Max(target.StunLeft, sw.StunSec)
			}
		}
	}
}

func (w *SimWorld) performMagicWave(z *MapZone, att *Actor, lengthM, widthM float64, slashKind string, opts CombatOpts, trueDmg int, slowSec float64, ailment string) {
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: att.ID, Kind: slashKind, X: att.X, Y: att.Y, Yaw: att.AimYaw, RadiusM: lengthM, WidthM: widthM, ArcDeg: 0, TTL: 0.24,
	})
	fx := math.Cos(att.AimYaw)
	fy := math.Sin(att.AimYaw)
	rx := -fy
	ry := fx
	halfW := widthM * 0.5
	queryR := lengthM + widthM
	if rewindTick, _ := w.attackerRewindTick(att); rewindTick > 0 {
		queryR += 3.5
	}
	candIDs := z.Grid.QueryRadius(att.X, att.Y, queryR)
	for _, cid := range candIDs {
		if cid == att.ID {
			continue
		}
		target := w.actors[cid]
		if target == nil || !target.Alive || target.MapID != att.MapID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(att, target) {
			continue
		}
		tr := target.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		checkStrip := func(tx, ty float64) bool {
			dx := WrapDelta(tx-att.X, MapSize)
			dy := WrapDelta(ty-att.Y, MapSize)
			fwd := dx*fx + dy*fy
			side := math.Abs(dx*rx + dy*ry)
			return fwd >= -0.25 && fwd <= lengthM+tr && side <= halfW+tr
		}
		rtx, rty := w.resolveTargetPosForAttacker(z, att, target)
		if (checkStrip(target.X, target.Y) || ((rtx != target.X || rty != target.Y) && checkStrip(rtx, rty))) && !segmentBlockedByBlastWall(z, att.X, att.Y, target.X, target.Y) {
			callOpts := opts
			callOpts.TrueDmg = trueDmg
			callOpts.ExtraEx = ailment
			w.ResolveCombatHit(att, target, callOpts)
			if slowSec > 0 && target.Alive {
				target.SlowLeft = math.Max(target.SlowLeft, slowSec)
			}
		}
	}
}

func (w *SimWorld) releaseGuidedThrow(z *MapZone, a *Actor, distM float64) {
	w.releaseGuidedThrowWithSkill(z, a, distM, w.consumeArmedSkillLocked(a))
}

func (w *SimWorld) releaseGuidedThrowWithSkill(z *MapZone, a *Actor, distM float64, armedSkill string) {
	prof := w.weaponProfileForActor(a)
	hitRatio := w.ComputeHitRatio(a, "WC")
	fatigueMult, _ := w.spendAttackStaminaLocked(a, "WC", prof, w.isClubWeaponMatched(a))
	a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
	a.FireSlowLeft = 0.50
	rad := prof.BlastRadiusM
	if rad <= 0 {
		rad = 1.4
	}
	homing := 0.0
	if w.isClubWeaponMatched(a) {
		homing = prof.HomingDegPerS
	}
	spd := prof.ProjectileMps
	if spd <= 0 {
		spd = 8.5
	}
	maxR := prof.RangeM
	if maxR <= 0 {
		maxR = 11.5
	}
	if w.isClubWeaponMatched(a) && a.ClubID == 3 {
		if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
			spd *= 1.0 + 0.05*float64(lv)
			maxR *= 1.0 + 0.05*float64(lv)
		}
	}
	if armedSkill == "c3_potential" {
		spd *= 1.5
		if homing < 360.0 {
			homing = 360.0
		}
	}
	yaw := a.AimYaw
	if hitRatio < 1.0 && armedSkill != "c3_potential" {
		yaw += (w.rng.Float64()*2.0 - 1.0) * (1.0 - hitRatio) * 0.16
	}
	if prof.Delivery == "proj_reverse_lob" {
		scale := prof.LobScale
		if scale <= 0 {
			scale = 2.0
		}
		scaledDist := clampFloat(distM*scale, 1.8, maxR)
		w.spawnLobbedProjectileEx(z, a, yaw, spd, scaledDist, rad, "WC", fatigueMult, homing, armedSkill)
	} else {
		kind := "thrown"
		col := "#fde047"
		hitRad := math.Max(0.42, prof.WidthM*0.5)
		if prof.WeaponClass == "wb_default" {
			kind = "bullet"
			col = "#cbd5e1"
			hitRad = 0.22
		}
		sx := WrapCoord(a.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
		sy := WrapCoord(a.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
		w.spawnStyledProjectileLocked(z, a, kind, sx, sy, yaw, spd, maxR, hitRad, "WC", fatigueMult, 0, 1.0, armedSkill, kind, "", "", col, nil, true, 0, nil)
	}
	w.consumeWeaponStackOnAttackLocked(a)
	a.BurstArmedSkill = armedSkill
	w.maybeQueueMultiHitLocked(a, "WC")
}

func (w *SimWorld) spawnLobbedProjectile(z *MapZone, att *Actor, yaw, speed, distM, landRadiusM float64, wepKey string, dmgMult, homingDeg float64) {
	w.spawnLobbedProjectileEx(z, att, yaw, speed, distM, landRadiusM, wepKey, dmgMult, homingDeg, "")
}

func (w *SimWorld) spawnLobbedProjectileEx(z *MapZone, att *Actor, yaw, speed, distM, landRadiusM float64, wepKey string, dmgMult, homingDeg float64, armedSkill string) {
	id := w.allocID()
	sx := WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.2), MapSize)
	sy := WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.2), MapSize)
	tx := WrapCoord(att.X+math.Cos(yaw)*distM, MapSize)
	ty := WrapCoord(att.Y+math.Sin(yaw)*distM, MapSize)
	flight := distM - (ActorRadius + 0.2)
	if flight < 0.8 {
		flight = 0.8
	}
	z.Projectiles[id] = &Projectile{
		ID:          id,
		OwnerID:     att.ID,
		Kind:        "thrown",
		WeaponKey:   wepKey,
		DmgMult:     dmgMult,
		X:           sx,
		Y:           sy,
		StartX:      sx,
		StartY:      sy,
		VX:          math.Cos(yaw) * speed,
		VY:          math.Sin(yaw) * speed,
		TargetX:     tx,
		TargetY:     ty,
		LandRadiusM: landRadiusM,
		Lobbed:      true,
		Damage:      100,
		HomingDeg:   homingDeg,
		DistLeft:    flight,
		MaxRangeM:   flight,
		DistM:       distM,
		ArmedSkill:  armedSkill,
	}
}

func (w *SimWorld) resolveC3EnchantOnTriggerLocked(p *Projectile, owner *Actor) string {
	if p == nil || p.ArmedSkill != "c3_enchant" || owner == nil || !owner.Alive {
		return ""
	}
	initActorSkillDefaults(owner)
	chosen := club3EnchantKeys[w.rng.Intn(len(club3EnchantKeys))]
	cur := owner.EnchantStacks[chosen]
	if cur < 150 {
		cur = minInt(150, cur+12)
		owner.EnchantStacks[chosen] = cur
	}
	owner.SkillUses["c3_enchant"]++
	p.ArmedSkill = ""
	if !owner.IsBot {
		w.pushLog(owner.ID, "combat", fmt.Sprintf("「附魔」激发【%s】属性（当前加成 +%d%%，累计附魔 %d 次）！", club3EnchantNames[chosen], cur, owner.SkillUses["c3_enchant"]))
	}
	return chosen
}

func (w *SimWorld) detonateLobImpact(z *MapZone, p *Projectile) {
	r := p.LandRadiusM
	if r <= 0 {
		r = 1.4
	}
	owner := w.actors[p.OwnerID]
	enchantEx := w.resolveC3EnchantOnTriggerLocked(p, owner)
	if p.Kind == "cannon" {
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: p.OwnerID, Kind: "explosion", SubKind: "wg_cannon", Color: "#f97316",
			X: p.X, Y: p.Y, RadiusM: r, ArcDeg: 360, TTL: 0.32,
		})
		z.SoundPings = append(z.SoundPings, SoundPing{
			ID: w.allocID(), Kind: "explosion", X: p.X, Y: p.Y, TTL: 2.0,
		})
	} else {
		col := p.Color
		if col == "" {
			col = "#f97316"
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: p.OwnerID, Kind: "WC_land", Color: col, X: p.X, Y: p.Y, RadiusM: r, ArcDeg: 360, TTL: 0.24,
		})
	}
	wk := p.WeaponKey
	if wk == "" {
		wk = "WC"
	}
	mult := p.DmgMult
	if mult <= 0 {
		mult = 1.0
	}
	for _, target := range w.actors {
		if target.ID == p.OwnerID || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(owner, target) {
			continue
		}
		if p.SharedHitIDs != nil && p.SharedHitIDs[target.ID] {
			continue
		}
		if TorusDistSq(p.X, p.Y, target.X, target.Y, MapSize) <= r*r && !segmentBlockedByBlastWall(z, p.X, p.Y, target.X, target.Y) {
			if p.SharedHitIDs != nil {
				p.SharedHitIDs[target.ID] = true
			}
			distM := p.DistM
			if owner != nil {
				distM = math.Sqrt(TorusDistSq(owner.X, owner.Y, target.X, target.Y, MapSize))
			}
			w.ResolveCombatHit(owner, target, CombatOpts{
				WeaponKey:        wk,
				DmgMult:          mult,
				WfSpFactor:       p.WfSpFactor,
				TrueDmg:          p.TrueDamage,
				SourceLabel:      "投掷命中",
				ArmedSkill:       p.ArmedSkill,
				DistM:            distM,
				EnchantBonusEx:   enchantEx,
				SkipMiniBlastVFX: p.SkipMiniBlastFX,
			})
		}
	}
}

func (w *SimWorld) spawnProjectile(z *MapZone, att *Actor, kind string, yaw, speed, rangeM float64, wepKey string, dmgMult float64, trueDmg int, slowSec float64, ailment string, homingDeg float64) {
	w.spawnProjectileEx(z, att, kind, yaw, speed, rangeM, wepKey, dmgMult, trueDmg, slowSec, ailment, homingDeg, "", false, 0)
}

func (w *SimWorld) spawnProjectileEx(z *MapZone, att *Actor, kind string, yaw, speed, rangeM float64, wepKey string, dmgMult float64, trueDmg int, slowSec float64, ailment string, homingDeg float64, armedSkill string, pierceObs bool, pierceTargets int) {
	id := w.allocID()
	var hitIDs map[uint64]bool
	if pierceTargets > 0 {
		hitIDs = make(map[uint64]bool)
	}
	z.Projectiles[id] = &Projectile{
		ID:              id,
		OwnerID:         att.ID,
		Kind:            kind,
		WeaponKey:       wepKey,
		DmgMult:         dmgMult,
		X:               WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize),
		Y:               WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize),
		VX:              math.Cos(yaw) * speed,
		VY:              math.Sin(yaw) * speed,
		Damage:          100,
		TrueDamage:      trueDmg,
		SlowSec:         slowSec,
		Ailment:         ailment,
		HomingDeg:       homingDeg,
		DistLeft:        rangeM,
		MaxRangeM:       rangeM,
		OrigSpeedMps:    speed,
		BaseYaw:         yaw,
		ArmedSkill:      armedSkill,
		PierceObstacles: pierceObs,
		PierceRemaining: pierceTargets,
		NoPierce:        pierceTargets == 0,
		HitIDs:          hitIDs,
	}
}

func (w *SimWorld) stepProjectiles(z *MapZone) {
	for pid, p := range z.Projectiles {
		if p.HomingDeg > 0 {
			if target := w.findHomingTarget(z, p); target != nil {
				dx := WrapDelta(target.X-p.X, MapSize)
				dy := WrapDelta(target.Y-p.Y, MapSize)
				desired := math.Atan2(dy, dx)
				cur := math.Atan2(p.VY, p.VX)
				spd := math.Hypot(p.VX, p.VY)
				diff := normalizeAngle(desired - cur)
				maxDelta := (p.HomingDeg * math.Pi / 180.0) * Dt
				if diff > maxDelta {
					diff = maxDelta
				} else if diff < -maxDelta {
					diff = -maxDelta
				}
				ny := cur + diff
				p.VX = math.Cos(ny) * spd
				p.VY = math.Sin(ny) * spd
			}
		}

		w.stepProjectileMotionLocked(z, p)
		prevX, prevY := p.X, p.Y
		stepDist := math.Hypot(p.VX, p.VY) * Dt
		p.X = WrapCoord(p.X+p.VX*Dt, MapSize)
		p.Y = WrapCoord(p.Y+p.VY*Dt, MapSize)
		p.DistLeft -= stepDist
		p.TraveledM += stepDist
		overheadLob := p.Lobbed && p.Kind != "cannon"
		if !p.PierceObstacles && !overheadLob && pointInsideObstacle(z, p.X, p.Y) {
			if p.Kind == "cannon" {
				p.X, p.Y = prevX, prevY
				w.detonateLobImpact(z, p)
			}
			delete(z.Projectiles, pid)
			continue
		}
		if p.DistLeft <= 0 {
			owner := w.actors[p.OwnerID]
			if p.Lobbed {
				w.detonateLobImpact(z, p)
			} else if p.EndBlastRadiusM > 0 && owner != nil {
				w.detonateBarragePointLocked(z, owner, p.X, p.Y, p.EndBlastRadiusM, p.Color, CombatOpts{
					WeaponKey: p.WeaponKey, DmgMult: p.DmgMult, TrueDmg: p.TrueDamage, WfSpFactor: p.WfSpFactor, SourceLabel: "弹道终爆", ArmedSkill: p.ArmedSkill,
				}, p.SharedHitIDs)
			} else if p.ArmedSkill == "c3_enchant" && p.WeaponKey == "WC" {
				w.resolveC3EnchantOnTriggerLocked(p, owner)
			}
			delete(z.Projectiles, pid)
			continue
		}

		owner := w.actors[p.OwnerID]
		for _, target := range w.actors {
			if target.ID == p.OwnerID || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(owner, target) {
				continue
			}
			if p.HitIDs != nil && p.HitIDs[target.ID] {
				continue
			}
			if target.DeflectLeft > 0 {
				dx := WrapDelta(p.X-target.X, MapSize)
				dy := WrapDelta(p.Y-target.Y, MapSize)
				if dx*dx+dy*dy <= 1.25*1.25 {
					ang := math.Atan2(dy, dx)
					if math.Abs(normalizeAngle(ang-target.AimYaw)) <= (80.0 * math.Pi / 180.0) {
						_, _, _, deflectBonus := calcClub2IntuitVars(target.SkillLevels["c2_intuit"])
						speedBoost := 1.2 + deflectBonus*0.5
						p.OwnerID = target.ID
						p.VX = -p.VX * speedBoost
						p.VY = -p.VY * speedBoost
						if p.DmgMult <= 0 {
							p.DmgMult = 1.0
						}
						p.DmgMult *= speedBoost
						p.DistLeft = 18.0
						z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "deflect", X: target.X, Y: target.Y, TTL: 1.2})
						if !target.IsBot {
							w.pushLog(target.ID, "combat", "完美偏折并反弹敌方来袭弹道！")
						}
						break
					}
				}
			}

			if overheadLob {
				// Overhead lobbed throws (wc_lob / St. Elmo Pillar) arc over intermediate targets and damage only on landing circle.
				continue
			}
			tr := target.RadiusM
			if tr <= 0 {
				tr = ActorRadius
			}
			hitPad := 0.2
			if p.RadiusM > hitPad {
				hitPad = p.RadiusM
			}
			if TorusDistSq(p.X, p.Y, target.X, target.Y, MapSize) <= (tr+hitPad)*(tr+hitPad) {
				if p.Kind == "cannon" {
					w.detonateLobImpact(z, p)
					delete(z.Projectiles, pid)
					break
				}
				if p.SharedHitIDs != nil {
					if p.SharedHitIDs[target.ID] {
						if p.NoPierce {
							delete(z.Projectiles, pid)
							break
						}
						continue
					}
					p.SharedHitIDs[target.ID] = true
				}
				wk := p.WeaponKey
				if wk == "" {
					wk = "WG"
				}
				mult := p.DmgMult
				if mult <= 0 {
					mult = 1.0
				}
				enchantEx := ""
				if wk == "WC" && p.ArmedSkill == "c3_enchant" {
					enchantEx = w.resolveC3EnchantOnTriggerLocked(p, owner)
				}
				w.ResolveCombatHit(owner, target, CombatOpts{
					WeaponKey:        wk,
					DmgMult:          mult,
					WfSpFactor:       p.WfSpFactor,
					TrueDmg:          p.TrueDamage,
					ExtraEx:          p.Ailment,
					SourceLabel:      "弹道命中",
					ArmedSkill:       p.ArmedSkill,
					EnchantBonusEx:   enchantEx,
					SkipMiniBlastVFX: p.SkipMiniBlastFX,
				})
				if p.SlowSec > 0 && target.Alive {
					target.SlowLeft = math.Max(target.SlowLeft, p.SlowSec)
				}
				if p.PierceRemaining > 0 && !p.NoPierce {
					p.PierceRemaining--
					if p.HitIDs == nil {
						p.HitIDs = make(map[uint64]bool)
					}
					p.HitIDs[target.ID] = true
					continue
				}
				delete(z.Projectiles, pid)
				break
			}
		}
	}
}

func (w *SimWorld) findHomingTarget(z *MapZone, p *Projectile) *Actor {
	curYaw := math.Atan2(p.VY, p.VX)
	var best *Actor
	bestD2 := 10.0 * 10.0
	owner := w.actors[p.OwnerID]
	for _, a := range w.actors {
		if a.ID == p.OwnerID || a.MapID != z.Meta.ID || !a.Alive || a.PhaseLeft > 0 || a.IsStealthing || areTeammates(owner, a) {
			continue
		}
		dx := WrapDelta(a.X-p.X, MapSize)
		dy := WrapDelta(a.Y-p.Y, MapSize)
		d2 := dx*dx + dy*dy
		if d2 > bestD2 {
			continue
		}
		ang := math.Atan2(dy, dx)
		if math.Abs(normalizeAngle(ang-curYaw)) <= 0.7 {
			bestD2 = d2
			best = a
		}
	}
	return best
}

func (w *SimWorld) applyDamage(att, target *Actor, rawDmg, trueDmg int, src, ailment string) {
	w.ResolveCombatHit(att, target, CombatOpts{
		WeaponKey:   w.equippedWeaponKey(att),
		DmgMult:     1.0,
		TrueDmg:     trueDmg,
		ExtraEx:     ailment,
		SourceLabel: src,
	})
}

func (w *SimWorld) effectiveAtt(a *Actor) int {
	att := a.BaseAtt
	if wep := a.Equipment["weapon"]; wep != nil {
		att += wep.Effect / 6
	}
	if strings.Contains(a.Injuries, "a") {
		att = int(float64(att) * 0.8)
	}
	att = int(math.Round(float64(att) * WeatherAttackFactor(w.gd, w.Match.WeatherID)))
	if att < 1 {
		att = 1
	}
	return att
}

func (w *SimWorld) effectiveDef(a *Actor) int {
	def := a.BaseDef + calcClub1WeaponDef(a)
	for _, slot := range []string{"body", "head", "arm", "foot", "accessory"} {
		if eq := a.Equipment[slot]; eq != nil {
			def += eq.Effect / 8
		}
	}
	if strings.Contains(a.Injuries, "b") {
		def = int(float64(def) * 0.8)
	}
	def = int(math.Round(float64(def) * WeatherDefendFactor(w.gd, w.Match.WeatherID)))
	if def < 0 {
		def = 0
	}
	return def
}

func (w *SimWorld) moveActorWithSlide(z *MapZone, a *Actor, dx, dy float64) {
	if dx == 0 && dy == 0 {
		return
	}
	r := a.RadiusM
	if r <= 0 {
		r = ActorRadius
	}
	nx := WrapCoord(a.X+dx, MapSize)
	if !circleHitsAnyObstacle(z, nx, a.Y, r) {
		a.X = nx
	}
	ny := WrapCoord(a.Y+dy, MapSize)
	if !circleHitsAnyObstacle(z, a.X, ny, r) {
		a.Y = ny
	}
}

func (w *SimWorld) findSafeSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	isTrapClear := func(x, y float64) bool {
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 2.5*2.5 {
				return false
			}
		}
		return true
	}
	minActorD2 := func(x, y float64) float64 {
		minD2 := math.MaxFloat64
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		return minD2
	}

	candidates := [][2]float64{{45, 45}, {16, 45}, {74, 45}, {45, 16}, {45, 74}, {12, 12}, {78, 78}}
	for _, pt := range candidates {
		if minActorD2(pt[0], pt[1]) >= 12.0*12.0 && !circleHitsAnyObstacle(z, pt[0], pt[1], ActorRadius+0.2) && isTrapClear(pt[0], pt[1]) {
			return pt[0], pt[1]
		}
	}

	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0
	for attempt := 0; attempt < 36; attempt++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.3) || !isTrapClear(x, y) {
			continue
		}
		d2 := minActorD2(x, y)
		if d2 >= 12.0*12.0 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return MapCenter, MapCenter
}

// findSafeTeleportSpawn selects an obstacle-free, trap-free arrival spot on target map that keeps maximal
// separation from existing NPCs and rival players, preventing fixed-center teleport camping.
func (w *SimWorld) findSafeTeleportSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	isClear := func(x, y float64) bool {
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.4) {
			return false
		}
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 3.0*3.0 {
				return false
			}
		}
		return true
	}
	minHostileD2 := func(x, y float64) float64 {
		minD2 := math.MaxFloat64
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		return minD2
	}

	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0
	for attempt := 0; attempt < 64; attempt++ {
		x := 7.0 + w.rng.Float64()*(MapSize-14.0)
		y := 7.0 + w.rng.Float64()*(MapSize-14.0)
		if !isClear(x, y) {
			continue
		}
		d2 := minHostileD2(x, y)
		if d2 >= 18.5*18.5 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return w.findSafeSpawn(z)
}

func circleHitsAnyObstacle(z *MapZone, cx, cy, r float64) bool {
	for _, ob := range z.Obstacles {
		ox := ob.X + ob.W*0.5
		oy := ob.Y + ob.H*0.5
		rx := ox + WrapDelta(cx-ox, MapSize)
		ry := oy + WrapDelta(cy-oy, MapSize)
		closestX := math.Max(ob.X, math.Min(rx, ob.X+ob.W))
		closestY := math.Max(ob.Y, math.Min(ry, ob.Y+ob.H))
		dx := rx - closestX
		dy := ry - closestY
		if dx*dx+dy*dy < r*r {
			return true
		}
	}
	return false
}

func pointInsideObstacle(z *MapZone, px, py float64) bool {
	for _, ob := range z.Obstacles {
		if px >= ob.X && px <= ob.X+ob.W && py >= ob.Y && py <= ob.Y+ob.H {
			return true
		}
	}
	return false
}

func (w *SimWorld) decayFX(z *MapZone) {
	keepSlashes := z.Slashes[:0]
	for i := range z.Slashes {
		s := &z.Slashes[i]
		if owner := w.actors[s.OwnerID]; owner != nil && owner.Alive && owner.MapID == z.Meta.ID && !isStaticSlashKind(s.Kind) {
			s.X = owner.X
			s.Y = owner.Y
			if s.Kind == "deflect" {
				s.Yaw = owner.AimYaw
			}
		}
		s.TTL -= Dt
		if s.TTL > 0 {
			keepSlashes = append(keepSlashes, *s)
		}
	}
	z.Slashes = keepSlashes

	keepSmokes := z.Smokes[:0]
	for i := range z.Smokes {
		z.Smokes[i].TTL -= Dt
		if z.Smokes[i].TTL > 0 {
			keepSmokes = append(keepSmokes, z.Smokes[i])
		}
	}
	z.Smokes = keepSmokes

	keepPings := z.SoundPings[:0]
	for i := range z.SoundPings {
		z.SoundPings[i].TTL -= Dt
		if z.SoundPings[i].TTL > 0 {
			keepPings = append(keepPings, z.SoundPings[i])
		}
	}
	z.SoundPings = keepPings

	keepFloats := z.Floats[:0]
	for i := range z.Floats {
		z.Floats[i].TTL -= Dt
		if z.Floats[i].TTL > 0 {
			keepFloats = append(keepFloats, z.Floats[i])
		}
	}
	z.Floats = keepFloats

	for cid, cp := range z.Corpses {
		cp.TTL -= Dt
		if cp.TTL <= 0 || (cp.Money <= 0 && len(cp.Items) == 0) {
			delete(z.Corpses, cid)
		}
	}
}

func (w *SimWorld) isHiddenFrom(target, viewer *Actor, d2 float64) bool {
	if target.ID == viewer.ID {
		return false
	}
	if target.PhaseLeft > 0 {
		if viewer != nil && viewer.IsBot {
			return true
		}
		// Completely invisible to enemy players until the final 0.5s pre-reveal spectral ghost window.
		if target.PhaseLeft > 0.5 {
			return true
		}
	}
	if viewer != nil && viewer.IsBot && isTeleportInvuln(target) {
		return true
	}
	if target.IsStealthing {
		detR := 2.5
		if club, ok := w.gd.ClubsByID[5]; ok && club.Mobility.DetectRadiusM > 0 {
			detR = club.Mobility.DetectRadiusM
		}
		if d2 > detR*detR {
			return true
		}
	}
	z := w.zones[viewer.MapID]
	if z != nil {
		if target.BushRevealLeft <= 0 {
			tb := bushIndexAt(z, target.X, target.Y)
			vb := bushIndexAt(z, viewer.X, viewer.Y)
			if tb >= 0 && tb != vb {
				return true
			}
		}
		for _, sm := range z.Smokes {
			targetInSmoke := TorusDistSq(target.X, target.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM
			viewerInSmoke := TorusDistSq(viewer.X, viewer.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM
			if targetInSmoke && !viewerInSmoke {
				return true
			}
		}
		if segmentBlockedByVisionWall(z, viewer.X, viewer.Y, target.X, target.Y) {
			return true
		}
	}
	return false
}

func (w *SimWorld) actorVisionBonusM(a *Actor) float64 {
	if a == nil {
		return 0
	}
	b := 0.0
	if a.ClubID == 3 && w.isClubWeaponMatched(a) && a.Level >= 9 {
		b += 1.5 // c3_hawkeye 枭眼
	}
	if a.ClubID == 5 && a.Level >= 3 && a.SkillChoices != nil && a.SkillChoices["c5_focus"] == "1" {
		b += 1.8 // c5_focus 索敌
	}
	return b
}

func (w *SimWorld) actorItemSenseM(a *Actor, base float64) float64 {
	if a != nil && a.ClubID == 5 && a.Level >= 3 && a.SkillChoices != nil && a.SkillChoices["c5_focus"] == "2" {
		return base + 3.0 // c5_focus 探物
	}
	return base
}

func (w *SimWorld) canSeeActor(viewer, target *Actor) bool {
	if viewer.ID == target.ID {
		return true
	}
	if viewer.MapID != target.MapID {
		return false
	}
	if areTeammates(viewer, target) {
		return true
	}
	dx := WrapDelta(target.X-viewer.X, MapSize)
	dy := WrapDelta(target.Y-viewer.Y, MapSize)
	d2 := dx*dx + dy*dy
	if w.isHiddenFrom(target, viewer, d2) {
		return false
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[viewer.StanceIdx]]
	r := stance.EnemyVisionM*WeatherVisionMult(w.Match.WeatherID) + w.actorVisionBonusM(viewer)
	if d2 <= r*r {
		return true
	}
	if scopeR := w.actorScopeFogRadiusLocked(viewer); scopeR > 0 && viewer.LastInput.AimDistM > 0 {
		maxDist := w.weaponProfileForActor(viewer).RangeM
		if maxDist < 21.0 {
			maxDist = 21.0
		}
		d := clampFloat(viewer.LastInput.AimDistM, 0, maxDist)
		cx := WrapCoord(viewer.X+math.Cos(viewer.AimYaw)*d, MapSize)
		cy := WrapCoord(viewer.Y+math.Sin(viewer.AimYaw)*d, MapSize)
		if TorusDistSq(target.X, target.Y, cx, cy, MapSize) <= scopeR*scopeR {
			return true
		}
	}
	if viewer.ClubID == 4 && w.isClubWeaponMatched(viewer) {
		bonusR := r + 7.5
		if d2 <= bonusR*bonusR {
			ang := math.Atan2(dy, dx)
			if math.Abs(normalizeAngle(ang-viewer.AimYaw)) <= (28.0 * math.Pi / 180.0) {
				return true
			}
		}
	}
	return false
}

// BuildSnapshotFor produces an AOI-filtered 30Hz snapshot with zero numeric leaks for enemies.
func (w *SimWorld) BuildSnapshotFor(tickNum, viewerID uint64) (protocol.WorldSnapshot, []protocol.LogEventPayload, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	viewer, ok := w.actors[viewerID]
	if !ok {
		return protocol.WorldSnapshot{}, nil, false
	}
	z := w.zones[viewer.MapID]
	if z == nil {
		return protocol.WorldSnapshot{}, nil, false
	}

	stance := w.gd.CombatMath.Stances[stanceOrder[viewer.StanceIdx]]

	nextMapIDs := w.Match.NextRestrictMapIDs()
	nextSet := make(map[int]bool, len(nextMapIDs))
	for _, nid := range nextMapIDs {
		nextSet[nid] = true
	}

	ackSeq := viewer.LastInput.Seq
	if viewer.LastQueuedSeq > 0 {
		ackSeq = viewer.ProcessedInputSeq
	}
	snap := protocol.WorldSnapshot{
		Tick:               tickNum,
		RoomMode:           w.Mode,
		MapID:              z.Meta.ID,
		MapName:            z.Meta.Name,
		Self:               w.toActorView(viewer, true),
		MatchPhase:         string(w.Match.Phase),
		RestrictStage:      w.Match.RestrictStage,
		MaxRestrictStages:  w.Match.Rules.MaxRestrictStages,
		NextRestrictSec:    w.Match.RestrictSec,
		WeatherID:          w.Match.WeatherID,
		WeatherName:        WeatherName(w.Match.WeatherID),
		NextRestrictMapIDs: nextMapIDs,
		EndingType:         w.Match.EndingType,
		EndingReason:       w.Match.EndingReason,
		LastInputSq:        ackSeq,
		ServerTimeMs:       time.Now().UnixMilli(),
	}
	if viewer.Player != nil && viewer.Player.RadarLeftSec > 0 && len(viewer.Player.RadarMarkers) > 0 {
		snap.RadarMarkers = append([]protocol.RadarMarkerView(nil), viewer.Player.RadarMarkers...)
	}

	for _, a := range w.actors {
		if a.ID == viewer.ID || !a.Alive || a.MapID != viewer.MapID {
			continue
		}
		if w.canSeeActor(viewer, a) {
			snap.Actors = append(snap.Actors, w.toActorView(a, false))
		}
	}
	sort.Slice(snap.Actors, func(i, j int) bool { return snap.Actors[i].ID < snap.Actors[j].ID })
	snap.BgmBooks, snap.BgmReason = w.resolveViewerBGM(viewer, z.Meta.Name, snap.Actors)

	itemSenseR := w.actorItemSenseM(viewer, stance.ItemSenseM)
	senseR2 := itemSenseR * itemSenseR
	candItemIDs := z.ItemGrid.QueryRadius(viewer.X, viewer.Y, itemSenseR)
	for _, gid := range candItemIDs {
		gi := z.Items[gid]
		if gi == nil {
			continue
		}
		if TorusDistSq(viewer.X, viewer.Y, gi.X, gi.Y, MapSize) <= senseR2 && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, gi.X, gi.Y) {
			snap.Items = append(snap.Items, protocol.GroundItemView{
				ID:          gi.ID,
				TemplateID:  gi.Item.TemplateID,
				ItemID:      gi.Item.ItemID,
				OriginName:  gi.Item.OriginName,
				EnhanceLv:   gi.Item.EnhanceLv,
				BehaviorID:  gi.Item.BehaviorID,
				WeaponClass: weaponClassForItem(&gi.Item),
				Name:        gi.Item.Name,
				Kind:        gi.Item.Kind,
				Effect:     gi.Item.Effect,
				Stack:      gi.Item.Stack,
				Flags:      append([]string(nil), gi.Item.Flags...),
				X:          gi.X,
				Y:          gi.Y,
				Tier:       gi.Tier,
			})
		}
	}
	sort.Slice(snap.Items, func(i, j int) bool { return snap.Items[i].ID < snap.Items[j].ID })

	trapDiscR := w.actorTrapDiscoverRadius(viewer)
	trapDiscR2 := trapDiscR * trapDiscR
	for _, tr := range z.Traps {
		sameTeam := viewer.TeamID != "" && tr.OwnerID != 0 && w.actors[tr.OwnerID] != nil && w.actors[tr.OwnerID].TeamID == viewer.TeamID
		if tr.OwnerID == viewer.ID || sameTeam || (TorusDistSq(viewer.X, viewer.Y, tr.X, tr.Y, MapSize) <= trapDiscR2 && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, tr.X, tr.Y)) {
			snap.Traps = append(snap.Traps, protocol.TrapView{
				ID:              tr.ID,
				OwnerID:         tr.OwnerID,
				Name:            tr.Name,
				X:               tr.X,
				Y:               tr.Y,
				RadiusM:         tr.RadiusM,
				DiscoverRadiusM: trapDiscR,
				IsNatural:       tr.OwnerID == 0,
			})
		}
	}
	sort.Slice(snap.Traps, func(i, j int) bool { return snap.Traps[i].ID < snap.Traps[j].ID })

	nearChestD2 := ChestOpenRadius * ChestOpenRadius
	for _, ch := range z.Chests {
		if segmentBlockedByVisionWall(z, viewer.X, viewer.Y, ch.X, ch.Y) {
			continue
		}
		tier := ch.Tier
		if tier == "" {
			tier = "large"
		}
		cv := protocol.ChestView{
			ID:        ch.ID,
			Tier:      tier,
			X:         ch.X,
			Y:         ch.Y,
			Opened:    ch.Opened,
			ItemCount: len(ch.Items),
		}
		d2 := TorusDistSq(viewer.X, viewer.Y, ch.X, ch.Y, MapSize)
		if ch.Opened && d2 <= ChestOpenRadius*ChestOpenRadius && len(ch.Items) > 0 {
			for ii, it := range ch.Items {
				cv.Items = append(cv.Items, buildBagItemView(ii, it))
			}
		}
		if d2 <= nearChestD2 && (!ch.Opened || len(ch.Items) > 0) {
			nearChestD2 = d2
			snap.NearChestID = ch.ID
		}
		snap.Chests = append(snap.Chests, cv)
	}
	nearCorpseD2 := CorpseInteractRadius * CorpseInteractRadius
	corpseVisR := math.Max(stance.EnemyVisionM, stance.ItemSenseM)
	for _, cp := range z.Corpses {
		d2 := TorusDistSq(viewer.X, viewer.Y, cp.X, cp.Y, MapSize)
		if d2 <= corpseVisR*corpseVisR && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, cp.X, cp.Y) {
			cv := protocol.CorpseView{
				ID:     cp.ID,
				Name:   cp.Name,
				Avatar: cp.Avatar,
				X:      cp.X,
				Y:      cp.Y,
				TTL:    cp.TTL,
				Money:  cp.Money,
			}
			for ii, it := range cp.Items {
				cv.Items = append(cv.Items, buildBagItemView(ii, it))
			}
			snap.Corpses = append(snap.Corpses, cv)
			if d2 <= nearCorpseD2 {
				nearCorpseD2 = d2
				snap.NearCorpseID = cp.ID
			}
		}
	}
	sort.Slice(snap.Corpses, func(i, j int) bool { return snap.Corpses[i].ID < snap.Corpses[j].ID })
	for _, ob := range z.Obstacles {
		snap.Obstacles = append(snap.Obstacles, protocol.ObstacleView{ID: ob.ID, Kind: ob.Kind, Style: ob.Style, X: ob.X, Y: ob.Y, W: ob.W, H: ob.H})
	}
	for _, bu := range z.Bushes {
		snap.Bushes = append(snap.Bushes, protocol.ObstacleView{ID: bu.ID, Kind: bu.Kind, Style: bu.Style, X: bu.X, Y: bu.Y, W: bu.W, H: bu.H})
	}
	for _, sc := range z.Scenery {
		snap.Scenery = append(snap.Scenery, protocol.SceneryView{ID: sc.ID, Kind: sc.Kind, Style: sc.Style, Label: sc.Label, X: sc.X, Y: sc.Y, W: sc.W, H: sc.H})
	}

	maxVisR := stance.EnemyVisionM*WeatherVisionMult(w.Match.WeatherID) + w.actorVisionBonusM(viewer)
	if viewer.ClubID == 4 && w.isClubWeaponMatched(viewer) {
		maxVisR += 7.5
	}
	for _, p := range z.Projectiles {
		isOverheadLob := p.Lobbed && p.Kind != "cannon"
		visible := p.OwnerID == viewer.ID
		if !visible {
			if isOverheadLob {
				visible = TorusDistSq(viewer.X, viewer.Y, p.X, p.Y, MapSize) <= maxVisR*maxVisR ||
					TorusDistSq(viewer.X, viewer.Y, p.TargetX, p.TargetY, MapSize) <= maxVisR*maxVisR
			} else {
				visible = TorusDistSq(viewer.X, viewer.Y, p.X, p.Y, MapSize) <= maxVisR*maxVisR && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, p.X, p.Y)
			}
		}
		if visible {
			pv := protocol.ProjectileView{
				ID: p.ID, OwnerID: p.OwnerID, Kind: p.Kind, SubPattern: p.SubPattern,
				Shape: p.Shape, Color: p.Color, Colors: p.Colors, RadiusM: p.RadiusM,
				X: p.X, Y: p.Y, VX: p.VX, VY: p.VY,
				TargetX: p.TargetX, TargetY: p.TargetY, LandRadiusM: p.LandRadiusM,
			}
			if isOverheadLob {
				pv.Lobbed = true
				pv.StartX = p.StartX
				pv.StartY = p.StartY
				maxFlight := p.MaxRangeM
				if maxFlight <= 0 {
					maxFlight = p.DistM
				}
				if maxFlight > 0 {
					pv.ArcProgress = clampFloat(1.0-p.DistLeft/maxFlight, 0, 1)
				}
			}
			snap.Projectiles = append(snap.Projectiles, pv)
		}
	}
	for _, m := range z.Mines {
		if m.OwnerID == viewer.ID || (TorusDistSq(viewer.X, viewer.Y, m.X, m.Y, MapSize) <= senseR2 && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, m.X, m.Y)) {
			pct := 1.0
			if m.ArmTotal > 0 {
				pct = 1.0 - m.ArmLeft/m.ArmTotal
			}
			if pct < 0 {
				pct = 0
			} else if pct > 1 {
				pct = 1
			}
			snap.Mines = append(snap.Mines, protocol.MineView{
				ID: m.ID, OwnerID: m.OwnerID, Elem: m.ElemEx, X: m.X, Y: m.Y, Armed: m.ArmLeft == 0, ArmPct: pct, RadiusM: m.RadiusM,
			})
		}
	}
	for _, s := range z.Slashes {
		snap.Slashes = append(snap.Slashes, protocol.SlashView{
			ID: s.ID, OwnerID: s.OwnerID, Kind: s.Kind, SubKind: s.SubKind, ComboStep: s.ComboStep, Elem: s.Elem, Color: s.Color, Colors: s.Colors,
			X: s.X, Y: s.Y, Yaw: s.Yaw, MinRadiusM: s.MinRadiusM, RadiusM: s.RadiusM, WidthM: s.WidthM, ArcDeg: s.ArcDeg, TTL: s.TTL,
		})
	}
	for _, sm := range z.Smokes {
		snap.Smokes = append(snap.Smokes, protocol.SmokeView{ID: sm.ID, X: sm.X, Y: sm.Y, RadiusM: sm.RadiusM, TTL: sm.TTL})
	}
	for _, sp := range z.SoundPings {
		snap.SoundPings = append(snap.SoundPings, protocol.SoundPingView{ID: sp.ID, Kind: sp.Kind, X: sp.X, Y: sp.Y, TTL: sp.TTL})
	}
	snap.CombatFloats = toCombatFloatViews(z.Floats)
	for i, it := range viewer.Inventory {
		if it.Name == "" {
			continue
		}
		snap.Inventory = append(snap.Inventory, buildBagItemView(i+2, it))
	}
	if viewer.TeamID != "" {
		for _, a := range w.actors {
			if a.ID != viewer.ID && !a.IsBot && a.TeamID == viewer.TeamID {
				mName := ""
				if mz := w.zones[a.MapID]; mz != nil {
					mName = mz.Meta.Name
				}
				snap.Teammates = append(snap.Teammates, protocol.TeammateView{
					ID:           a.ID,
					Name:         a.Name,
					Avatar:       a.Avatar,
					MapID:        a.MapID,
					MapName:      mName,
					X:            a.X,
					Y:            a.Y,
					HP:           a.HP,
					MaxHP:        a.MaxHP,
					WeaponKey:    w.equippedWeaponKey(a),
					Alive:        a.Alive,
					Disconnected: a.Player != nil && a.Player.Disconnected,
				})
			}
		}
		sort.Slice(snap.Teammates, func(i, j int) bool { return snap.Teammates[i].ID < snap.Teammates[j].ID })
	}

	// Live summary of all 11 Quick Mode maps
	for _, mid := range w.zoneOrder {
		mz := w.zones[mid]
		pCnt, nCnt := 0, 0
		for _, a := range w.actors {
			if a.Alive && a.MapID == mid {
				if a.IsBot {
					nCnt++
				} else {
					pCnt++
				}
			}
		}
		snap.Maps = append(snap.Maps, protocol.MapListEntry{
			ID:             mz.Meta.ID,
			Name:           mz.Meta.Name,
			Tag:            mz.Meta.Tag,
			Description:    mz.Meta.Description,
			IsDeepZone:     mz.Meta.IsDeepZone,
			Restricted:     mz.Meta.Restricted,
			NextRestricted: nextSet[mz.Meta.ID],
			IsShop:         mz.Meta.IsShop,
			PlayerCount:    pCnt,
			NpcCount:       nCnt,
		})
	}

	evLogs := append([]protocol.LogEventPayload(nil), w.logs[viewerID]...)
	w.logs[viewerID] = nil

	return snap, evLogs, true
}

func (w *SimWorld) toActorView(a *Actor, isSelf bool) protocol.ActorView {
	club := w.gd.ClubsByID[a.ClubID]
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	prof := w.weaponProfileForActor(a)
	stance := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]

	var sectorBonus, sectorHalf float64
	if a.ClubID == 4 && matched {
		sectorBonus = 7.5
		sectorHalf = 28.0
	}
	var detRadius float64
	if a.ClubID == 5 && matched {
		detRadius = club.Mobility.DetectRadiusM
	}

	wepEff := 0
	wepStack := -1
	var wepFlags []string
	wepName := prof.Name
	if wItem := a.Equipment["weapon"]; wItem != nil {
		wepEff = wItem.Effect
		wepStack = wItem.Stack
		if len(wItem.Flags) > 0 {
			wepFlags = append([]string(nil), wItem.Flags...)
		}
		if wItem.Name != "" {
			wepName = wItem.Name
		}
	}

	armed, pending := 0, 0
	if z := w.zones[a.MapID]; z != nil {
		for _, m := range z.Mines {
			if m.OwnerID == a.ID {
				if m.ArmLeft == 0 {
					armed++
				} else {
					pending++
				}
			}
		}
	}

	tier := a.Tier
	if tier == "" {
		tier = "player"
	}
	npcTypeName := ""
	if a.IsBot {
		npcTypeName = NpcTypeName(a.NpcType)
	}
	radius := a.RadiusM
	if radius <= 0 {
		radius = ActorRadius
	}

	inBushNow := actorInBush(w.zones[a.MapID], a)
	phaseWindupPct := 0.0
	if a.PhaseWindup > 0 {
		tot := club.Mobility.WindupSec
		if tot <= 0 {
			tot = 0.35
		}
		phaseWindupPct = clampFloat(1.0-a.PhaseWindup/tot, 0.05, 1.0)
	}
	view := protocol.ActorView{
		ID:            a.ID,
		Name:          a.Name,
		IsBot:         a.IsBot,
		Tier:          tier,
		NpcType:       a.NpcType,
		NpcTypeName:   npcTypeName,
		Level:         a.Level,
		RadiusM:       radius,
		Avatar:        a.Avatar,
		ClubID:        a.ClubID,
		ClubName:      club.Name,
		ClubWeaponKey: club.PrimaryWeaponKey,
		TeamID:        a.TeamID,
		WeaponKey:     wepKey,
		WeaponClass:   prof.WeaponClass,
		WeaponName:    wepName,
		WeaponMatched: matched,
		Stance:        stanceOrder[a.StanceIdx],
		X:             a.X,
		Y:             a.Y,
		AimYaw:        a.AimYaw,
		HPState:       FormatHPState(a.HP, a.MaxHP),
		SPState:       FormatSPState(a.SP, a.MaxSP),
		RageState:     FormatRageState(a.Rage),
		WepeState:     FormatWepeState(wepEff),
		Injuries:      a.Injuries,
		Ailments:      a.Ailments,
		MagAmmo:       a.MagAmmo,
		MagMax:        a.MagMax,
		ReloadLeft:    a.ReloadLeft,
		MobilityCD:    a.MobilityCD,
		ActiveCD:      a.ActiveCD,
		EnemyVisionM:      stance.EnemyVisionM*WeatherVisionMult(w.Match.WeatherID) + w.actorVisionBonusM(a),
		ItemSenseM:        w.actorItemSenseM(a, stance.ItemSenseM),
		SectorBonusM:      sectorBonus,
		SectorHalfDeg:     sectorHalf,
		DetectRadiusM:     detRadius,
		TrapDetectRadiusM: w.actorTrapDiscoverRadius(a),
		SuperArmor:        a.IsCharging || (matched && a.ClubID == 1 && a.AttackWindup > 0) || (a.AttackWindup > 0 && a.PendingAtkSkill == "c1_stalk"),
		Invulnerable:   a.PhaseLeft > 0 || isTeleportInvuln(a),
		Stealth:        a.IsStealthing || a.PhaseLeft > 0 || (inBushNow && a.BushRevealLeft <= 0),
		BushRevealed:   inBushNow && a.BushRevealLeft > 0,
		Sprinting:      a.IsSprinting,
		Dashing:        a.DashLeft > 0,
		Rolling:        a.RollLeft > 0,
		Charging:       a.IsCharging,
		PhaseWindupPct: phaseWindupPct,
		PhaseLeft:      a.PhaseLeft,
		SpeedMps:      a.CurrentSpeed,
		Deflecting:    a.DeflectLeft > 0,
		Staggered:       a.StaggerLeft > 0,
		Stunned:         a.StunLeft > 0,
		Slowed:          a.SlowLeft > 0 || strings.Contains(a.Ailments, "i"),
		ShieldFlashLeft: a.ShieldFlashLeft,
		UnbrokenTalent:  a.UnbrokenTalent,
		AimingThrow:     a.IsAimingThrow,
		AimDistM:        a.AimDistM,
		ArmedMines:      armed,
		PendingMines:    pending,
		MaxMines:        w.maxDeployedMines(a),
		Kills:           a.Kills,
		Alive:           a.Alive,
		Disconnected:    a.Player != nil && a.Player.Disconnected,
	}
	w.actorProtocolSelfExtrasLocked(a, &view, prof)

	if isSelf {
		view.HP = a.HP
		view.MaxHP = a.MaxHP
		view.SP = a.SP
		view.MaxSP = a.MaxSP
		view.Att = w.effectiveAtt(a)
		view.Def = w.effectiveDef(a)
		view.BaseAtt = a.BaseAtt
		view.BaseDef = a.BaseDef
		view.SS = a.SS
		view.MaxSS = a.MaxSS
		view.SingCD = a.SingCD
		view.RP = a.RP
		view.Hacked = w.Match.Hacked || w.Match.HackLeftSec > 0
		view.Exp = a.Exp
		view.ExpNext = w.expToNextLevel(a.Level)
		view.Rage = a.Rage
		view.Money = a.Money
		view.SkillPoints = a.SkillPoints
		view.WeaponEffect = wepEff
		view.WeaponStack = wepStack
		view.WeaponFlags = wepFlags
		view.Proficiencies = a.Proficiencies
		view.SkillLevels = a.SkillLevels
		view.ArmedSkillID = a.ArmedSkillID
		if len(a.SkillCDs) > 0 {
			view.SkillCDs = make(map[string]float64, len(a.SkillCDs))
			for k, v := range a.SkillCDs {
				view.SkillCDs[k] = v
			}
		}
		if len(a.SkillUses) > 0 {
			view.SkillUses = make(map[string]int, len(a.SkillUses))
			for k, v := range a.SkillUses {
				view.SkillUses[k] = v
			}
		}
		if len(a.SkillChoices) > 0 {
			view.SkillChoices = make(map[string]string, len(a.SkillChoices))
			for k, v := range a.SkillChoices {
				view.SkillChoices[k] = v
			}
		}
		if len(a.EnchantStacks) > 0 {
			view.EnchantStacks = make(map[string]int, len(a.EnchantStacks))
			for k, v := range a.EnchantStacks {
				view.EnchantStacks[k] = v
			}
		}
		steadyPct := calcClub4SteadyPct(a)
		if len(a.BuffTimers) > 0 || steadyPct > 0 {
			view.BuffTimers = make(map[string]float64, len(a.BuffTimers)+1)
			for k, v := range a.BuffTimers {
				view.BuffTimers[k] = v
			}
			if steadyPct > 0 {
				view.BuffTimers["c4_steady"] = steadyPct
			}
		}
		view.RecoilFXKind = a.RecoilFXKind
		view.RecoilFXLeft = a.RecoilFXLeft
		view.FireSlowLeft = a.FireSlowLeft
		if wepKey == "WG" || wepKey == "WJ" {
			view.GunSpreadDeg, view.GunMaxSpreadDeg = w.computeGunSpreadDegLocked(a, wepKey, prof, a.ArmedSkillID)
		}
		var selfWep *config.ItemSpec
		if a.Equipment != nil {
			selfWep = a.Equipment["weapon"]
		}
		gunRule := gunAmmoRuleForItem(selfWep)
		if gunRule.IsGun {
			view.Unreloadable = !gunRule.CanReload
			view.RequiredAmmoKind = gunRule.AllowedKind
			view.RequiredAmmoLabel = gunRule.AllowedLabel
			view.GunButtReady = a.MagAmmo <= 0 && a.ReloadLeft == 0 && (!gunRule.CanReload || w.findCompatibleAmmoSlot(a, selfWep) < 0)
		}
		if z := w.zones[a.MapID]; z != nil {
			view.InShopMap = z.Meta.IsShop
		}
		for _, slot := range []string{"weapon", "body", "head", "arm", "foot", "accessory"} {
			if eq := a.Equipment[slot]; eq != nil {
				_ = eq.Compile()
				view.Equipment = append(view.Equipment, protocol.EquipSlotView{
					Slot: slot, TemplateID: eq.TemplateID, ItemID: eq.ItemID, OriginName: eq.OriginName, EnhanceLv: eq.EnhanceLv, BehaviorID: eq.BehaviorID, WeaponClass: weaponClassForItem(eq), Name: eq.Name, Kind: eq.Kind, Effect: eq.Effect, Stack: eq.Stack, Flags: append([]string(nil), eq.Flags...),
				})
			} else {
				view.Equipment = append(view.Equipment, protocol.EquipSlotView{Slot: slot})
			}
		}
		if a.TeleportActive {
			switch {
			case a.TeleportLeft > 3.0:
				view.TeleportPhase = "casting"
			case a.TeleportLeft > 2.0:
				view.TeleportPhase = "transition"
			case a.TeleportLeft > 1.0:
				view.TeleportPhase = "materializing"
			default:
				view.TeleportPhase = "ghost"
			}
			view.TeleportLeft = a.TeleportLeft
			if tz := w.zones[a.TeleportTargetID]; tz != nil {
				view.TeleportTarget = tz.Meta.Name
			}
		}
		if a.Channel.Active {
			view.ChannelKind = a.Channel.Kind
			view.ChannelLabel = a.Channel.Label
			view.ChannelLeft = a.Channel.LeftSec
			view.ChannelCanMove = !a.Channel.MoveCancels
			if a.Channel.TotalSec > 0 {
				view.ChannelPct = math.Max(0, math.Min(1, 1.0-a.Channel.LeftSec/a.Channel.TotalSec))
			}
		}
	}

	return view
}

func buildBagItemView(slot int, it config.ItemSpec) protocol.BagItemView {
	_ = it.Compile()
	meta := config.ResolveItemBehavior(&it)
	return protocol.BagItemView{
		Slot:        slot,
		TemplateID:  it.TemplateID,
		ItemID:      it.ItemID,
		OriginName:  it.OriginName,
		EnhanceLv:   it.EnhanceLv,
		BehaviorID:  it.BehaviorID,
		WeaponClass: weaponClassForItem(&it),
		Name:        it.Name,
		Kind:        it.Kind,
		Effect:      it.Effect,
		Stack:       it.Stack,
		Flags:       append([]string(nil), it.Flags...),
		IsEquipment: IsEquipmentKind(it.Kind),
		IsAmmo:      isAmmoKind(it.Kind),
		NeedsTarget: meta.NeedsTarget,
		TargetKind:  meta.TargetKind,
	}
}

func isTeleportInvuln(a *Actor) bool {
	return a != nil && a.TeleportActive && a.TeleportLeft <= 2.0
}

func isActorPhasedOrGhost(a *Actor) bool {
	return a != nil && (a.PhaseLeft > 0 || isTeleportInvuln(a))
}

func (w *SimWorld) clearAllNpcAggroLocked(targetID uint64) {
	if targetID == 0 {
		return
	}
	for _, a := range w.actors {
		if a.IsBot && a.NPC != nil && a.NPC.AggroTargetID == targetID {
			a.NPC.AggroTargetID = 0
			a.NPC.AggroTimer = 0
		}
	}
}

func (w *SimWorld) pushLog(id uint64, channel, text string) {
	w.logs[id] = append(w.logs[id], protocol.LogEventPayload{Channel: channel, Text: text})
}

func normalizeVec(x, y float64) (float64, float64) {
	l := math.Hypot(x, y)
	if l < 1e-6 {
		return 0, 0
	}
	return x / l, y / l
}

func normalizeAngle(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a <= -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func classifyBossBgmTag(isBot bool, npcType int, tier, name string) string {
	if !isBot {
		return ""
	}
	if npcType == 1 || strings.Contains(name, "红暮") || strings.Contains(name, "蓝凝") {
		return "realcrimzure"
	}
	if tier == "boss" {
		return "event"
	}
	return ""
}

func (w *SimWorld) markCombatBossBGM(att, target *Actor) {
	if target == nil {
		return
	}
	if att != nil && att.Player != nil {
		if tag := classifyBossBgmTag(target.IsBot, target.NpcType, target.Tier, target.Name); tag != "" {
			att.Player.BgmCombatTag = tag
			att.Player.BgmCombatMapID = att.MapID
			att.Player.BgmCombatLeft = 12.0
		}
	}
	if target.Player != nil && att != nil {
		if tag := classifyBossBgmTag(att.IsBot, att.NpcType, att.Tier, att.Name); tag != "" {
			target.Player.BgmCombatTag = tag
			target.Player.BgmCombatMapID = target.MapID
			target.Player.BgmCombatLeft = 12.0
		}
	}
}

// resolveViewerBGM resolves active BGM book(s) following legacy priority:
// triggered event_bgmbook > weather 18 event > boss sight/combat > map pls_bgm > regular_bgm.
func (w *SimWorld) resolveViewerBGM(viewer *Actor, mapName string, visibleActors []protocol.ActorView) ([]string, string) {
	if viewer != nil && viewer.Player != nil && viewer.Player.BgmEventLeft > 0 && len(viewer.Player.BgmEventBook) > 0 {
		reason := viewer.Player.BgmEventReason
		if reason == "" {
			reason = "事件BGM"
		}
		return append([]string(nil), viewer.Player.BgmEventBook...), reason
	}
	if w.Match.WeatherID == 18 {
		if w.gd != nil && len(w.gd.Audio.EventBGM["wth18"]) > 0 {
			return append([]string(nil), w.gd.Audio.EventBGM["wth18"]...), "天象事件 · 光玉雨"
		}
		return []string{"wth18"}, "天象事件 · 光玉雨"
	}
	sawBossTag := ""
	for _, va := range visibleActors {
		tag := classifyBossBgmTag(va.IsBot, va.NpcType, va.Tier, va.Name)
		if tag == "realcrimzure" {
			return []string{"realcrimzure"}, "首领遭遇 · 红暮"
		}
		if tag == "event" && sawBossTag == "" {
			sawBossTag = "event"
		}
	}
	if sawBossTag == "event" {
		return []string{"event"}, "终局决战 · Boss战"
	}
	if viewer != nil && viewer.Player != nil && viewer.Player.BgmCombatLeft > 0 && viewer.Player.BgmCombatMapID == viewer.MapID {
		switch viewer.Player.BgmCombatTag {
		case "realcrimzure":
			return []string{"realcrimzure"}, "首领交战 · 红暮"
		case "event":
			return []string{"event"}, "终局交战 · Boss战"
		}
	}
	if w.gd != nil && viewer != nil {
		if books := w.gd.Audio.PlsBGM[strconv.Itoa(viewer.MapID)]; len(books) > 0 {
			return append([]string(nil), books...), fmt.Sprintf("区域主题 · %s", mapName)
		}
		if len(w.gd.Audio.RegularBGM) > 0 {
			return append([]string(nil), w.gd.Audio.RegularBGM...), "常态探索"
		}
	}
	return []string{"besynthed"}, "常态探索"
}
