package engine

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

const (
	Dt                   = 1.0 / 30.0
	ActorRadius          = 0.45
	ChestOpenRadius      = 2.3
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
	Rage          int
	Money         int
	SkillPoints      int
	Exp              int
	Proficiencies    map[string]int
	SkillLevels      map[string]int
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

	MobilityCD       float64
	ActiveCD         float64
	AttackCD         float64
	AttackWindup     float64
	PendingAtkCmd    string // "attack" | "stun"
	PendingBurstHits int
	BurstTimer       float64
	BurstAimYaw      float64
	BurstWepKey      string
	ComboStep        int
	ComboResetT      float64
	ShieldFlashLeft  float64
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

	LastInput protocol.InputFrame
	Inventory []config.ItemSpec
}

type GroundItem struct {
	ID   uint64
	Item config.ItemSpec
	X, Y float64
	Tier string
}

type Chest struct {
	ID       uint64
	X, Y     float64
	Opened   bool
	RareLoot []config.ItemSpec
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

type Projectile struct {
	ID          uint64
	OwnerID     uint64
	Kind        string // "bullet" | "talisman" | "thrown"
	WeaponKey   string
	DmgMult     float64
	WfSpFactor  float64
	X, Y        float64
	VX, VY      float64
	TargetX     float64
	TargetY     float64
	LandRadiusM float64
	Lobbed      bool
	Damage      int
	TrueDamage  int
	SlowSec     float64
	Ailment     string // optional "p" | "u" | "i"
	HomingDeg   float64
	DistLeft    float64
}

type Mine struct {
	ID         uint64
	OwnerID    uint64
	WeaponKey  string
	DmgMult    float64
	X, Y       float64
	ArmLeft    float64
	ArmTotal   float64
	RadiusM    float64
	Damage     int
}

type SlashFX struct {
	ID      uint64
	OwnerID uint64
	Kind    string
	X, Y    float64
	Yaw     float64
	RadiusM float64
	WidthM  float64
	ArcDeg  float64
	TTL     float64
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

// MapZone isolates physics, chests, ground loot, projectiles, mines, and grid per map ID.
type MapZone struct {
	Meta        ActiveMapMeta
	Grid        SpatialGrid
	Obstacles   []config.RectObstacle
	Bushes      []config.RectObstacle
	Chests      []*Chest
	Corpses     map[uint64]*Corpse
	Items       map[uint64]*GroundItem
	Projectiles map[uint64]*Projectile
	Mines       map[uint64]*Mine
	Slashes     []SlashFX
	Smokes      []SmokeCloud
	SoundPings  []SoundPing
	Floats      []CombatFloat
}

// SimWorld encapsulates the mutable 30Hz authoritative simulation across all active maps.
type SimWorld struct {
	mu            sync.Mutex
	gd            *config.GameData
	rng           *rand.Rand
	nextID        uint64
	currentTick   uint64
	history       *PositionHistory
	expiredActors []uint64
	zones         map[int]*MapZone
	zoneOrder     []int
	actors        map[uint64]*Actor
	logs          map[uint64][]protocol.LogEventPayload
	Match         MatchState
}

func NewSimWorld(gd *config.GameData) *SimWorld {
	return NewSimWorldWithSeed(gd, 20261128)
}

// NewSimWorldWithSeed initializes an authoritative 30Hz match world with a room-specific PRNG seed.
func NewSimWorldWithSeed(gd *config.GameData, seed int64) *SimWorld {
	rules := QuickModeRules()
	w := &SimWorld{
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
		z := &MapZone{
			Meta:        meta,
			Corpses:     make(map[uint64]*Corpse),
			Items:       make(map[uint64]*GroundItem),
			Projectiles: make(map[uint64]*Projectile),
			Mines:       make(map[uint64]*Mine),
			Obstacles: []config.RectObstacle{
				{ID: fmt.Sprintf("m%d_cov_nw", meta.ID), Kind: "cover", X: 18, Y: 18, W: 3.2, H: 3.2},
				{ID: fmt.Sprintf("m%d_cov_ne", meta.ID), Kind: "cover", X: 38.8, Y: 18, W: 3.2, H: 3.2},
				{ID: fmt.Sprintf("m%d_cov_sw", meta.ID), Kind: "cover", X: 18, Y: 38.8, W: 3.2, H: 3.2},
				{ID: fmt.Sprintf("m%d_cov_se", meta.ID), Kind: "cover", X: 38.8, Y: 38.8, W: 3.2, H: 3.2},
			},
			Bushes: []config.RectObstacle{
				{ID: fmt.Sprintf("m%d_bush_n", meta.ID), Kind: "bush", X: 27.5, Y: 11, W: 5, H: 4},
				{ID: fmt.Sprintf("m%d_bush_s", meta.ID), Kind: "bush", X: 27.5, Y: 45, W: 5, H: 4},
			},
		}

		rarePool, groundPool := SplitMapLoot(w.gd, w.gd.MapsByID[meta.ID], meta.BranchIdx)

		// 2 fixed chests per map stocked with strictly rare/fixed items.
		chestPts := [][2]float64{{15, 15}, {45, 45}}
		for ci, pt := range chestPts {
			var boxLoot []config.ItemSpec
			for k := 0; k < 3; k++ {
				if len(rarePool) > 0 {
					boxLoot = append(boxLoot, rarePool[(ci*3+k)%len(rarePool)])
				}
			}
			if len(boxLoot) == 0 {
				boxLoot = []config.ItemSpec{
					{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1},
					{Name: "精良长刀", Kind: "WK", Effect: 180, Stack: 35},
				}
			}
			z.Chests = append(z.Chests, &Chest{
				ID:       w.allocID(),
				X:        pt[0],
				Y:        pt[1],
				RareLoot: boxLoot,
			})
		}

		// Ground drops
		coords := [][2]float64{
			{25, 29}, {35, 29}, {30, 23}, {30, 36},
			{10, 30}, {50, 30}, {30, 8}, {30, 52},
			{14, 46}, {46, 14}, {22, 12}, {40, 48},
			{6, 6}, {54, 54},
		}
		if meta.ID == 0 {
			// Place exact matching recipe pairs right around Map 0 spawn for instant crafting verification.
			craftStarters := []config.ItemSpec{
				{Name: "杂炊", Kind: "HS", Effect: 60, Stack: 2},
				{Name: "松茸", Kind: "HH", Effect: 40, Stack: 2},
				{Name: "咖喱", Kind: "HS", Effect: 70, Stack: 2},
				{Name: "面包", Kind: "HH", Effect: 120, Stack: 2},
				{Name: "针筒", Kind: "Y", Effect: 1, Stack: 2},
				{Name: "疗伤药", Kind: "HH", Effect: 80, Stack: 2},
			}
			for i, pt := range coords {
				var it config.ItemSpec
				if i < len(craftStarters) {
					it = craftStarters[i]
				} else if len(groundPool) > 0 {
					it = groundPool[(i-len(craftStarters))%len(groundPool)]
				} else {
					it = config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2}
				}
				iid := w.allocID()
				z.Items[iid] = &GroundItem{ID: iid, Item: it, X: pt[0], Y: pt[1], Tier: "ground"}
			}
		} else {
			for i, pt := range coords {
				it := config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2}
				if len(groundPool) > 0 {
					it = groundPool[(i+meta.ID)%len(groundPool)]
				}
				iid := w.allocID()
				z.Items[iid] = &GroundItem{ID: iid, Item: it, X: pt[0], Y: pt[1], Tier: "ground"}
			}
		}

		w.zones[meta.ID] = z
		w.zoneOrder = append(w.zoneOrder, meta.ID)
	}
	w.initMatchScheduleLocked()
	w.spawnInitialWave()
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
	order = append(order, others...)
	if hasMap33 {
		order = append(order, 33)
	}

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
	return 6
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
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.gd.ClubsByID[clubID]; !ok {
		clubID = 2
	}
	id := w.allocID()
	club := w.gd.ClubsByID[clubID]
	prof := w.gd.Weapons.Profiles[club.PrimaryWeaponKey]

	inv := []config.ItemSpec{
		{Name: "面包", Kind: "HH", Effect: 120, Stack: 3},
		{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2},
		{Name: "制式长刀", Kind: "WK", Effect: 145, Stack: 40},
	}
	if clubID == 4 {
		inv = append(inv, config.ItemSpec{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 24})
	}

	w.actors[id] = &Actor{
		ID:             id,
		MapID:          0,
		Name:           name,
		Tier:           "player",
		Player:         &PlayerRuntime{UserID: userID, CustomVars: make(map[string]any)},
		Level:          0,
		RadiusM:        ActorRadius,
		SpeedMult:      1.0,
		Avatar:         avatar,
		ClubID:         clubID,
		StanceIdx:      0,
		X:              30,
		Y:              30,
		HP:             400,
		MaxHP:          400,
		SP:             400,
		MaxSP:          400,
		BaseAtt:        48,
		BaseDef:        22,
		Money:          1200,
		SkillPoints:    5,
		LastDamagedAgo: 10.0,
		ReloadAmmoSlot: -1,
		Proficiencies: map[string]int{
			"WP": 20, "WK": 20, "WC": 20, "WG": 20, "WD": 20, "WF": 20,
		},
		SkillLevels: map[string]int{},
		Equipment: map[string]*config.ItemSpec{
			"weapon": {Name: prof.Name, Kind: club.PrimaryWeaponKey, Effect: 95, Stack: -1},
		},
		MagAmmo:   w.wgMagSize(),
		MagMax:    w.wgMagSize(),
		Alive:     true,
		Inventory: inv,
	}
	w.Match.ValidPlayers++
	w.Match.AlivePlayers++
	w.pushLog(id, "system", fmt.Sprintf("进入 11 图快速模式（初始 2 禁 / 每禁 +3 图 / 3 禁后强制结束｜当前天气：%s）。", WeatherName(w.Match.WeatherID)))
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
	a.LastInput = protocol.InputFrame{}
	a.Channel = ChannelState{}
	a.IsCharging = false
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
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
	a.LastInput = protocol.InputFrame{}
	a.Channel = ChannelState{}
	a.IsCharging = false
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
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

func (w *SimWorld) SetInput(id uint64, in protocol.InputFrame) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	prevBits := a.LastInput.ActionBit
	edgeBits := (prevBits | in.ActionBit) & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
	a.LastInput = in
	a.LastInput.ActionBit = (in.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack)) | edgeBits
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
	a.Equipment["weapon"] = &config.ItemSpec{Name: prof.Name, Kind: c.PrimaryWeaponKey, Effect: 95, Stack: -1}
	a.IsCharging = false
	a.ChargeElapsed = 0
	a.DashLeft = 0
	a.PhaseLeft = 0
	a.PhaseWindup = 0
	a.RollLeft = 0
	a.SprintAccel = 0
	a.IsSprinting = false
	a.IsStealthing = false
	a.StaggerLeft = 0
	a.DeflectLeft = 0
	a.MagAmmo = w.magSizeForWeapon(c.PrimaryWeaponKey)
	a.MagMax = w.magSizeForWeapon(c.PrimaryWeaponKey)
	a.ReloadLeft = 0
	a.ReloadAmmoSlot = -1
	a.PendingBurstHits = 0
	a.BurstTimer = 0
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.ComboStep = 0
	a.MobilityCD = 0
	a.ActiveCD = 0
	if (c.PrimaryWeaponKey == "WG" || c.PrimaryWeaponKey == "WJ") && w.findCompatibleAmmoSlot(a, c.PrimaryWeaponKey) < 0 && len(a.Inventory) < MaxBagSlots {
		a.Inventory = append(a.Inventory, config.ItemSpec{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 24})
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

	for _, ch := range z.Chests {
		if ch.Opened {
			continue
		}
		if TorusDistSq(a.X, a.Y, ch.X, ch.Y, MapSize) <= ChestOpenRadius*ChestOpenRadius {
			const chestSPCost = 10
			if a.SP < chestSPCost {
				w.pushLog(id, "system", fmt.Sprintf("体力不足 %d，无法撬开高价值宝箱！", chestSPCost))
				return
			}
			a.SP -= chestSPCost
			ch.Opened = true
			loot := ch.RareLoot
			if len(loot) == 0 {
				loot = []config.ItemSpec{{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1}}
			}
			for i, it := range loot {
				ang := float64(i) * (2.0 * math.Pi / float64(len(loot)))
				iid := w.allocID()
				z.Items[iid] = &GroundItem{
					ID:   iid,
					Item: it,
					X:    WrapCoord(ch.X+math.Cos(ang)*1.3, MapSize),
					Y:    WrapCoord(ch.Y+math.Sin(ang)*1.3, MapSize),
					Tier: "chest",
				}
			}
			w.pushLog(id, "loot", fmt.Sprintf("消耗 %d 体力开启固定高价值宝箱！稀有战利品已爆散至周围地面。", chestSPCost))
			return
		}
	}

	var best *GroundItem
	bestDist := ItemPickupRadius * ItemPickupRadius
	for _, gi := range z.Items {
		d2 := TorusDistSq(a.X, a.Y, gi.X, gi.Y, MapSize)
		if d2 <= bestDist {
			bestDist = d2
			best = gi
		}
	}
	if best == nil {
		w.pushLog(id, "loot", "脚下或宝箱交互范围内暂无可拾取物。")
		return
	}
	if slot := w.addBagItemLocked(a, best.Item); slot > 0 {
		delete(z.Items, best.ID)
		w.pushLog(id, "loot", fmt.Sprintf("拾取「%s」放入背包 %d 号位。", best.Item.Name, slot))
		return
	}
	w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法自动拾取「%s」（请从黄框/附近栏拖至 2~7 号槽位替换）。", best.Item.Name))
}

func (w *SimWorld) UseBagSlot(id uint64, hotbarSlot int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	itemPtr, okSlot := w.bagSlotPtrLocked(a, hotbarSlot)
	if !okSlot {
		return
	}
	it := *itemPtr
	idx := hotbarSlot - 2
	if isAmmoKind(it.Kind) {
		wepKey := w.equippedWeaponKey(a)
		if wepKey != "WG" && wepKey != "WJ" {
			w.pushLog(id, "loot", fmt.Sprintf("「%s」为弹药，需装备射系(WG/WJ)武器方可使用装填。", it.Name))
			return
		}
		if a.MagAmmo >= a.MagMax {
			w.pushLog(id, "combat", fmt.Sprintf("当前弹匣已满 (%d/%d)，无需装填。", a.MagAmmo, a.MagMax))
			return
		}
		w.startReloadLocked(a, idx)
		return
	}
	if IsEquipmentKind(it.Kind) {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」为武器/防具，无法在快捷键直接使用，请按 M 打开右侧菜单「装备」页穿戴。", it.Name))
		return
	}
	sec, moveCancels, dmgCancels, ok := w.channelRuleForItem(it)
	if !ok {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」(%s) 可作为合成材料或特殊道具。", it.Name, it.Kind))
		return
	}
	a.Channel = ChannelState{
		Active:        true,
		Kind:          "consume",
		Label:         fmt.Sprintf("服用「%s」", it.Name),
		TotalSec:      sec,
		LeftSec:       sec,
		MoveCancels:   moveCancels,
		DamageCancels: dmgCancels,
		Slot:          hotbarSlot,
	}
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

func (w *SimWorld) detonateMinesLocked(a *Actor) {
	id := a.ID
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	exploded := 0
	for mid, m := range z.Mines {
		if m.OwnerID != id || m.ArmLeft > 0 {
			continue
		}
		delete(z.Mines, mid)
		exploded++
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: id, Kind: "explosion", X: m.X, Y: m.Y, RadiusM: m.RadiusM, ArcDeg: 360, TTL: 0.35,
		})
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "explosion", X: m.X, Y: m.Y, TTL: 2.2})
		mult := m.DmgMult
		if mult <= 0 {
			mult = 1.65
		}
		wk := m.WeaponKey
		if wk == "" {
			wk = "WD"
		}
		for _, target := range w.actors {
			if !target.Alive || target.ID == id || target.MapID != a.MapID || areTeammates(a, target) {
				continue
			}
			if TorusDistSq(m.X, m.Y, target.X, target.Y, MapSize) <= m.RadiusM*m.RadiusM {
				w.ResolveCombatHit(a, target, CombatOpts{
					WeaponKey:   wk,
					DmgMult:     mult,
					ExtraEx:     "u",
					SourceLabel: "引爆爆破",
				})
			}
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

func (w *SimWorld) AdminResetMatch() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.resetMatchLocked(0, false)
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【管理员重置】本房间已重置回 0禁 初始状态（初始 2 禁，天气：%s）。", WeatherName(w.Match.WeatherID)))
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
		a.X, a.Y = 30, 30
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
			a.Player.CustomVars = make(map[string]any)
		}
	}
	for _, z := range w.zones {
		z.Corpses = make(map[uint64]*Corpse)
		z.Mines = make(map[uint64]*Mine)
		z.Projectiles = make(map[uint64]*Projectile)
		for _, ch := range z.Chests {
			ch.Opened = false
		}
	}
	w.Match.Teams = make(map[string]string)
	w.Match.Vars = make(map[string]any)
	w.initMatchScheduleLocked()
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
	for _, a := range w.actors {
		if a.Alive {
			if z := w.zones[a.MapID]; z != nil {
				z.Grid.Insert(a.ID, a.X, a.Y)
			}
		}
	}

	for _, a := range w.actors {
		w.tickCooldowns(a)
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
	dec(&a.ComboResetT)
	if a.ComboResetT == 0 {
		a.ComboStep = 0
	}
	dec(&a.RevealedTimer)
	dec(&a.DeflectLeft)
	dec(&a.StunLeft)
	dec(&a.SlowLeft)
	dec(&a.ShieldFlashLeft)
	dec(&a.RecoilFXLeft)
	if a.RecoilFXLeft == 0 {
		a.RecoilFXKind = ""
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
			// Entering Phase 3: 2~3s invulnerable materialization on target map
			tz := w.zones[a.TeleportTargetID]
			if tz != nil {
				a.MapID = a.TeleportTargetID
				a.X, a.Y = w.findSafeSpawn(tz)
				z = tz
				if !a.IsBot {
					w.pushLog(a.ID, "system", fmt.Sprintf("已抵达「%s」，无敌实体化并获 1s 落地虚化保护！", tz.Meta.Name))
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
			a.BurstTimer = 0.08
			w.fireBurstFollowupLocked(z, a)
		}
	}

	ghostLocked := a.TeleportActive && a.TeleportLeft <= 1.0

	if !ghostLocked {
		holdingAtk := (in.ActionBit & protocol.ActionHoldAttack) != 0
		if wepKey == "WC" && !a.IsBot {
			profWC := w.gd.Weapons.Profiles["WC"]
			dist := in.AimDistM
			if dist < 1.8 {
				dist = 1.8
			} else if dist > profWC.RangeM {
				dist = profWC.RangeM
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
				w.releaseGuidedThrow(z, a, dist)
			} else if !holdingAtk {
				a.IsAimingThrow = false
			}
		} else {
			a.IsAimingThrow = false
		}
		a.WasHoldingAttack = holdingAtk

		if (in.ActionBit&protocol.ActionMobilityTap) != 0 && a.IsCharging && a.ChargeElapsed >= 0.1 {
			a.IsCharging = false
			a.ChargeElapsed = 0
			a.StaggerLeft = club.Mobility.StaggerSec
			return
		}
		if (in.ActionBit&protocol.ActionMobilityTap) != 0 && a.MobilityCD == 0 && !a.IsCharging && a.DashLeft == 0 && a.RollLeft == 0 && a.PhaseWindup == 0 && a.PhaseLeft == 0 {
			if !matched {
				if !a.IsBot {
					w.pushLog(a.ID, "system", fmt.Sprintf("当前武器(%s)与社团「%s」(%s系)不匹配，社团专属位移与特殊技能已禁用！", wepKey, club.Name, club.PrimaryWeaponKey))
				}
			} else {
				w.startMobility(a, club, in)
			}
		}

		if (in.ActionBit&protocol.ActionAttack) != 0 && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging && !(wepKey == "WC" && holdingAtk) {
			if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
				a.SprintAccel = 0
				a.MobilityCD = club.Mobility.CooldownSec
			}
			if a.IsStealthing {
				a.IsStealthing = false
				a.RevealedTimer = 1.0
			}
			w.triggerAttack(z, a)
		}
		if (in.ActionBit&protocol.ActionActive) != 0 && a.ActiveCD == 0 && !a.IsCharging {
			if !matched {
				if !a.IsBot {
					w.pushLog(a.ID, "system", fmt.Sprintf("当前武器(%s)与社团「%s」(%s系)不匹配，无法发动社团特殊技能「%s」！", wepKey, club.Name, club.PrimaryWeaponKey, club.Active.Name))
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
				w.triggerActive(z, a, club)
			}
		}
	} else {
		a.IsAimingThrow = false
		a.WasHoldingAttack = false
	}

	var vx, vy float64
	mx, my := normalizeVec(in.MoveX, in.MoveY)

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
			if target.ID == a.ID || !target.Alive || target.MapID != a.MapID || areTeammates(a, target) {
				continue
			}
			if TorusDistSq(a.X, a.Y, target.X, target.Y, MapSize) <= (ActorRadius*2.2)*(ActorRadius*2.2) {
				w.ResolveCombatHit(a, target, CombatOpts{
					WeaponKey:   "WP",
					DmgMult:     1.25,
					SourceLabel: "冲撞",
				})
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
			ratio = 0.20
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
	if wep == nil || !hasFlagToken(wep.Flags, "r") {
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
		a.PendingBurstHits = extra
		a.BurstTimer = 0.08
		a.BurstAimYaw = a.AimYaw
		a.BurstWepKey = wepKey
	}
}

func (w *SimWorld) fireBurstFollowupLocked(z *MapZone, a *Actor) {
	wepKey := a.BurstWepKey
	if wepKey == "" {
		wepKey = w.equippedWeaponKey(a)
	}
	prof, ok := w.gd.Weapons.Profiles[wepKey]
	if !ok {
		return
	}
	hitRatio := w.ComputeHitRatio(a, wepKey)
	switch wepKey {
	case "WK", "WP", "WN":
		rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
		arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
		w.performMeleeArc(z, a, rngM, arcDeg, wepKey, CombatOpts{
			WeaponKey:      wepKey,
			DmgMult:        0.78,
			SourceLabel:    "连击追击",
			AllowMeleeWear: wepKey == "WK" || wepKey == "WP",
			SkipMultiHit:   true,
		})
	case "WF":
		width := prof.WidthM
		if width <= 0 {
			width = 1.5
		}
		width *= (0.75 + 0.25*hitRatio)
		w.performMagicWave(z, a, prof.RangeM, width, "WF_wave", CombatOpts{
			WeaponKey:    "WF",
			DmgMult:      0.72,
			WfSpFactor:   0.85,
			ExtraEx:      "i",
			SourceLabel:  "连击灵波",
			SkipMultiHit: true,
		}, 12, 1.5, "i")
		w.consumeWeaponStackOnAttackLocked(a)
	case "WG", "WJ":
		if a.MagAmmo <= 0 || a.ReloadLeft > 0 {
			a.PendingBurstHits = 0
			return
		}
		a.MagAmmo--
		yaw := a.AimYaw
		if hitRatio < 1.0 {
			yaw += (w.rng.Float64()*2.0 - 1.0) * (1.0 - hitRatio) * 0.22
		}
		if !w.tryLagCompBulletHit(z, a, yaw, prof.ProjectileMps, prof.RangeM, CombatOpts{
			WeaponKey:    wepKey,
			DmgMult:      0.75,
			SourceLabel:  "连射补枪",
			SkipMultiHit: true,
		}) {
			w.spawnProjectile(z, a, "bullet", yaw, prof.ProjectileMps, prof.RangeM, wepKey, 0.75, 0, 0, "", 0)
		}
		if a.MagAmmo == 0 && (a.IsBot || w.findCompatibleAmmoSlot(a, wepKey) >= 0) {
			w.startReloadLocked(a, -1)
		}
	case "WC":
		dist := a.LastInput.AimDistM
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
		w.spawnLobbedProjectile(z, a, a.AimYaw, prof.ProjectileMps, dist, rad, "WC", 0.75, homing)
		w.consumeWeaponStackOnAttackLocked(a)
	}
}

func (w *SimWorld) triggerAttack(z *MapZone, a *Actor) {
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	prof, ok := w.gd.Weapons.Profiles[wepKey]
	if !ok {
		prof = w.gd.Weapons.Profiles["WN"]
	}
	hitRatio := w.ComputeHitRatio(a, wepKey)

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
		rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
		arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
		w.performMeleeArc(z, a, rngM, arcDeg, "WK", CombatOpts{
			WeaponKey:      "WK",
			DmgMult:        mult,
			SourceLabel:    "斩击",
			AllowMeleeWear: true,
		})
		w.maybeQueueMultiHitLocked(a, wepKey)
	case "WP", "WN":
		a.AttackCD = (prof.WindupSec+prof.RecoverySec)/hitRatio + 0.05
		a.AttackWindup = prof.WindupSec / hitRatio
		a.PendingAtkCmd = "attack"
	case "WF": // WF: Forward strip close-range magic wave
		fatigueMult, wfSpFactor := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		trueDmg := 0
		slowSec := 0.0
		ailment := ""
		if matched {
			trueDmg = 20
			slowSec = 2.5
			ailment = "i"
		}
		width := prof.WidthM
		if width <= 0 {
			width = 1.5
		}
		width *= (0.75 + 0.25*hitRatio)
		w.performMagicWave(z, a, prof.RangeM, width, "WF_wave", CombatOpts{
			WeaponKey:   "WF",
			DmgMult:     0.85 * fatigueMult,
			TrueDmg:     trueDmg,
			WfSpFactor:  wfSpFactor,
			ExtraEx:     ailment,
			SourceLabel: "灵力波",
		}, trueDmg, slowSec, ailment)
		w.consumeWeaponStackOnAttackLocked(a)
		w.maybeQueueMultiHitLocked(a, wepKey)
	case "WC": // WC: Guided lobbed throw (release distance)
		dist := a.LastInput.AimDistM
		if dist <= 0 {
			dist = 7.5
		}
		if dist < 1.8 {
			dist = 1.8
		} else if dist > prof.RangeM {
			dist = prof.RangeM
		}
		w.releaseGuidedThrow(z, a, dist)
	case "WG", "WJ": // WG/WJ: Slower fire rate + magazine & bag-ammo reload + emergency gun-butt
		if a.MagMax <= 0 {
			a.MagMax = w.magSizeForWeapon(wepKey)
			a.MagAmmo = a.MagMax
		}
		if a.ReloadLeft > 0 {
			return
		}
		if a.MagAmmo <= 0 {
			if !a.IsBot && w.findCompatibleAmmoSlot(a, wepKey) < 0 {
				// Empty mag with zero compatible ammo -> Emergency Gun-Butt melee (WP, wepe/5)
				a.AttackCD = 0.48
				if a.SP >= 6 {
					a.SP -= 6
				}
				w.performMeleeArc(z, a, 1.8, 95, "gunbutt", CombatOpts{
					WeaponKey:   "WP",
					IsGunButt:   true,
					DmgMult:     1.0,
					SourceLabel: "枪托近战",
				})
				return
			}
			w.startReloadLocked(a, -1)
			return
		}
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		a.MagAmmo--
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		shotYaw := a.AimYaw
		if hitRatio < 1.0 {
			shotYaw += (w.rng.Float64()*2.0 - 1.0) * (1.0 - hitRatio) * 0.22
		}
		if !w.tryLagCompBulletHit(z, a, shotYaw, prof.ProjectileMps, prof.RangeM, CombatOpts{
			WeaponKey:   wepKey,
			DmgMult:     fatigueMult,
			SourceLabel: "射击",
		}) {
			w.spawnProjectile(z, a, "bullet", shotYaw, prof.ProjectileMps, prof.RangeM, wepKey, fatigueMult, 0, 0, "", 0)
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 1.8})
		w.maybeQueueMultiHitLocked(a, wepKey)
		if a.MagAmmo == 0 && (a.IsBot || w.findCompatibleAmmoSlot(a, wepKey) >= 0) {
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
			a.AttackCD = 0.25
			if !a.IsBot {
				if !matched {
					w.pushLog(a.ID, "combat", fmt.Sprintf("非爆系社团仅可同时部署基础上限 %d 枚爆炸物，请按 E 引爆后再部署。", maxCap))
				} else {
					w.pushLog(a.ID, "combat", fmt.Sprintf("已达当前最大爆炸物部署上限 (%d/%d 枚)，请按 E 引爆或前往技能树升级「多雷同步部署」。", deployed, maxCap))
				}
			}
			return
		}
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		fuse := prof.FuseDelaySec / (0.70 + 0.30*hitRatio)
		rad := prof.BlastRadiusM * (0.75 + 0.25*hitRatio)
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		mid := w.allocID()
		z.Mines[mid] = &Mine{
			ID:        mid,
			OwnerID:   a.ID,
			WeaponKey: "WD",
			DmgMult:   1.65 * fatigueMult,
			X:         a.X,
			Y:         a.Y,
			ArmLeft:   fuse,
			ArmTotal:  fuse,
			RadiusM:   rad,
			Damage:    180,
		}
		w.consumeWeaponStackOnAttackLocked(a)
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("已埋设遥控爆炸物 (%d/%d)，%.1fs 后进入可起爆状态（按 E 同步起爆）。", deployed+1, maxCap, fuse))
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
		a.DeflectLeft = 0.65
		z.Slashes = append(z.Slashes, SlashFX{ID: w.allocID(), OwnerID: a.ID, Kind: "deflect", X: a.X, Y: a.Y, Yaw: a.AimYaw, RadiusM: 1.5, ArcDeg: 150, TTL: 0.55})
		if !a.IsBot {
			w.pushLog(a.ID, "combat", "展开刀光偏折架势，可反弹正面来袭弹道！")
		}
	case 1:
		a.AttackWindup = prof.WindupSec / hitRatio
		a.PendingAtkCmd = "stun"
	case 9: // WF Active: Extended wide forward spirit wave
		_, wfFactor := w.spendAttackStaminaLocked(a, "WF", prof, true)
		w.performMagicWave(z, a, prof.RangeM+1.8, 2.2, "WF_wave", CombatOpts{
			WeaponKey:   "WF",
			DmgMult:     1.15,
			TrueDmg:     24,
			WfSpFactor:  wfFactor,
			ExtraEx:     "i",
			SourceLabel: "灵波爆发",
		}, 24, 2.5, "i")
	case 3: // WC Active: 3-way spread slower homing throw
		for _, off := range []float64{-0.26, 0, 0.26} {
			w.spawnLobbedProjectile(z, a, a.AimYaw+off, prof.ProjectileMps, 8.5, prof.BlastRadiusM, "WC", 0.65, prof.HomingDegPerS*1.3)
		}
		w.consumeWeaponStackOnAttackLocked(a)
	case 4: // WG Active: Precision suppress shot (also uses magazine)
		if a.ReloadLeft > 0 {
			return
		}
		wepKey := w.equippedWeaponKey(a)
		if a.MagAmmo <= 0 {
			w.startReloadLocked(a, -1)
			return
		}
		a.MagAmmo--
		if !w.tryLagCompBulletHit(z, a, a.AimYaw, prof.ProjectileMps*1.25, prof.RangeM+4.0, CombatOpts{
			WeaponKey:   wepKey,
			DmgMult:     1.35,
			SourceLabel: "压制狙击",
		}) {
			w.spawnProjectile(z, a, "bullet", a.AimYaw, prof.ProjectileMps*1.25, prof.RangeM+4.0, wepKey, 1.35, 0, 0, "", 0)
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: a.X, Y: a.Y, TTL: 2.0})
		if a.MagAmmo == 0 && (a.IsBot || w.findCompatibleAmmoSlot(a, wepKey) >= 0) {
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

func (w *SimWorld) finishDelayedAttack(z *MapZone, a *Actor) {
	wepKey := w.equippedWeaponKey(a)
	if wepKey != "WN" {
		wepKey = "WP"
	}
	prof := w.gd.Weapons.Profiles[wepKey]
	fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, w.isClubWeaponMatched(a))
	hitRatio := w.ComputeHitRatio(a, wepKey)
	dmgMult := 1.25 * fatigueMult
	stun := 0.0
	srcLabel := "重击"
	if a.PendingAtkCmd == "stun" {
		dmgMult *= 1.2
		stun = 1.2
		srcLabel = "重击破防"
	}
	a.PendingAtkCmd = ""
	rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
	arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
	w.performMeleeArc(z, a, rngM, arcDeg, wepKey, CombatOpts{
		WeaponKey:      wepKey,
		DmgMult:        dmgMult,
		SourceLabel:    srcLabel,
		AllowMeleeWear: wepKey == "WP",
	})
	if stun > 0 {
		// Apply stun to nearby targets in front arc
		halfRad := (arcDeg * 0.5) * (math.Pi / 180.0)
		for _, target := range w.actors {
			if target.ID == a.ID || !target.Alive || target.MapID != a.MapID || areTeammates(a, target) {
				continue
			}
			dx := WrapDelta(target.X-a.X, MapSize)
			dy := WrapDelta(target.Y-a.Y, MapSize)
			if dx*dx+dy*dy <= (rngM+ActorRadius)*(rngM+ActorRadius) && math.Abs(normalizeAngle(math.Atan2(dy, dx)-a.AimYaw)) <= halfRad {
				target.StunLeft = math.Max(target.StunLeft, stun)
			}
		}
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
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: att.ID, Kind: slashKind, X: att.X, Y: att.Y, Yaw: att.AimYaw, RadiusM: rangeM, ArcDeg: arcDeg, TTL: 0.22,
	})
	halfRad := (arcDeg * 0.5) * (math.Pi / 180.0)
	queryR := rangeM + ActorRadius
	if rewindTick, _ := w.attackerRewindTick(att); rewindTick > 0 {
		queryR += 3.5
	}
	candIDs := z.Grid.QueryRadius(att.X, att.Y, queryR)
	wearApplied := false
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
		checkPoint := func(tx, ty float64) bool {
			dx := WrapDelta(tx-att.X, MapSize)
			dy := WrapDelta(ty-att.Y, MapSize)
			if dx*dx+dy*dy > (rangeM+tr)*(rangeM+tr) {
				return false
			}
			ang := math.Atan2(dy, dx)
			return math.Abs(normalizeAngle(ang-att.AimYaw)) <= halfRad
		}
		rx, ry := w.resolveTargetPosForAttacker(z, att, target)
		if checkPoint(target.X, target.Y) || ((rx != target.X || ry != target.Y) && checkPoint(rx, ry)) {
			callOpts := opts
			if wearApplied {
				callOpts.AllowMeleeWear = false
			}
			wearApplied = true
			w.ResolveCombatHit(att, target, callOpts)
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
		if checkStrip(target.X, target.Y) || ((rtx != target.X || rty != target.Y) && checkStrip(rtx, rty)) {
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
	prof := w.gd.Weapons.Profiles["WC"]
	hitRatio := w.ComputeHitRatio(a, "WC")
	fatigueMult, _ := w.spendAttackStaminaLocked(a, "WC", prof, w.isClubWeaponMatched(a))
	a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
	rad := prof.BlastRadiusM
	if rad <= 0 {
		rad = 1.4
	}
	homing := 0.0
	if w.isClubWeaponMatched(a) {
		homing = prof.HomingDegPerS
	}
	yaw := a.AimYaw
	if hitRatio < 1.0 {
		yaw += (w.rng.Float64()*2.0 - 1.0) * (1.0 - hitRatio) * 0.16
	}
	w.spawnLobbedProjectile(z, a, yaw, prof.ProjectileMps, distM, rad, "WC", fatigueMult, homing)
	w.consumeWeaponStackOnAttackLocked(a)
	w.maybeQueueMultiHitLocked(a, "WC")
}

func (w *SimWorld) spawnLobbedProjectile(z *MapZone, att *Actor, yaw, speed, distM, landRadiusM float64, wepKey string, dmgMult, homingDeg float64) {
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
		VX:          math.Cos(yaw) * speed,
		VY:          math.Sin(yaw) * speed,
		TargetX:     tx,
		TargetY:     ty,
		LandRadiusM: landRadiusM,
		Lobbed:      true,
		Damage:      100,
		HomingDeg:   homingDeg,
		DistLeft:    flight,
	}
}

func (w *SimWorld) detonateLobImpact(z *MapZone, p *Projectile) {
	r := p.LandRadiusM
	if r <= 0 {
		r = 1.4
	}
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: p.OwnerID, Kind: "WC_land", X: p.X, Y: p.Y, RadiusM: r, ArcDeg: 360, TTL: 0.24,
	})
	owner := w.actors[p.OwnerID]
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
		if TorusDistSq(p.X, p.Y, target.X, target.Y, MapSize) <= r*r {
			w.ResolveCombatHit(owner, target, CombatOpts{
				WeaponKey:   wk,
				DmgMult:     mult,
				SourceLabel: "投掷命中",
			})
		}
	}
}

func (w *SimWorld) spawnProjectile(z *MapZone, att *Actor, kind string, yaw, speed, rangeM float64, wepKey string, dmgMult float64, trueDmg int, slowSec float64, ailment string, homingDeg float64) {
	id := w.allocID()
	z.Projectiles[id] = &Projectile{
		ID:         id,
		OwnerID:    att.ID,
		Kind:       kind,
		WeaponKey:  wepKey,
		DmgMult:    dmgMult,
		X:          WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize),
		Y:          WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize),
		VX:         math.Cos(yaw) * speed,
		VY:         math.Sin(yaw) * speed,
		Damage:     100,
		TrueDamage: trueDmg,
		SlowSec:    slowSec,
		Ailment:    ailment,
		HomingDeg:  homingDeg,
		DistLeft:   rangeM,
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

		stepDist := math.Hypot(p.VX, p.VY) * Dt
		p.X = WrapCoord(p.X+p.VX*Dt, MapSize)
		p.Y = WrapCoord(p.Y+p.VY*Dt, MapSize)
		p.DistLeft -= stepDist
		if pointInsideObstacle(z, p.X, p.Y) {
			delete(z.Projectiles, pid)
			continue
		}
		if p.DistLeft <= 0 {
			if p.Lobbed {
				w.detonateLobImpact(z, p)
			}
			delete(z.Projectiles, pid)
			continue
		}

		owner := w.actors[p.OwnerID]
		for _, target := range w.actors {
			if target.ID == p.OwnerID || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || isTeleportInvuln(target) || areTeammates(owner, target) {
				continue
			}
			if target.DeflectLeft > 0 {
				dx := WrapDelta(p.X-target.X, MapSize)
				dy := WrapDelta(p.Y-target.Y, MapSize)
				if dx*dx+dy*dy <= 1.25*1.25 {
					ang := math.Atan2(dy, dx)
					if math.Abs(normalizeAngle(ang-target.AimYaw)) <= (80.0 * math.Pi / 180.0) {
						p.OwnerID = target.ID
						p.VX = -p.VX * 1.2
						p.VY = -p.VY * 1.2
						if p.DmgMult <= 0 {
							p.DmgMult = 1.0
						}
						p.DmgMult *= 1.2
						p.DistLeft = 18.0
						z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "deflect", X: target.X, Y: target.Y, TTL: 1.2})
						if !target.IsBot {
							w.pushLog(target.ID, "combat", "完美偏折并反弹敌方来袭弹道！")
						}
						break
					}
				}
			}

			tr := target.RadiusM
			if tr <= 0 {
				tr = ActorRadius
			}
			if TorusDistSq(p.X, p.Y, target.X, target.Y, MapSize) <= (tr+0.2)*(tr+0.2) {
				owner := w.actors[p.OwnerID]
				wk := p.WeaponKey
				if wk == "" {
					wk = "WG"
				}
				mult := p.DmgMult
				if mult <= 0 {
					mult = 1.0
				}
				w.ResolveCombatHit(owner, target, CombatOpts{
					WeaponKey:   wk,
					DmgMult:     mult,
					TrueDmg:     p.TrueDamage,
					ExtraEx:     p.Ailment,
					SourceLabel: "弹道命中",
				})
				if p.SlowSec > 0 && target.Alive {
					target.SlowLeft = math.Max(target.SlowLeft, p.SlowSec)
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
	def := a.BaseDef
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
	candidates := [][2]float64{{30, 30}, {10, 30}, {50, 30}, {30, 10}, {30, 50}, {8, 8}, {52, 52}}
	for _, pt := range candidates {
		safe := true
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if TorusDistSq(pt[0], pt[1], a.X, a.Y, MapSize) < 12.0*12.0 {
				safe = false
				break
			}
		}
		if safe && !circleHitsAnyObstacle(z, pt[0], pt[1], ActorRadius) {
			return pt[0], pt[1]
		}
	}
	return 30, 30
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
		z.Slashes[i].TTL -= Dt
		if z.Slashes[i].TTL > 0 {
			keepSlashes = append(keepSlashes, z.Slashes[i])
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
		for _, sm := range z.Smokes {
			targetInSmoke := TorusDistSq(target.X, target.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM
			viewerInSmoke := TorusDistSq(viewer.X, viewer.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM
			if targetInSmoke && !viewerInSmoke {
				return true
			}
		}
	}
	return false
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
	r := stance.EnemyVisionM * WeatherVisionMult(w.Match.WeatherID)
	if d2 <= r*r {
		return true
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

	snap := protocol.WorldSnapshot{
		Tick:               tickNum,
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
		LastInputSq:        viewer.LastInput.Seq,
		ServerTimeMs:       time.Now().UnixMilli(),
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

	senseR2 := stance.ItemSenseM * stance.ItemSenseM
	for _, gi := range z.Items {
		if TorusDistSq(viewer.X, viewer.Y, gi.X, gi.Y, MapSize) <= senseR2 {
			snap.Items = append(snap.Items, protocol.GroundItemView{
				ID: gi.ID, Name: gi.Item.Name, Kind: gi.Item.Kind, Effect: gi.Item.Effect, Stack: gi.Item.Stack, Flags: append([]string(nil), gi.Item.Flags...), X: gi.X, Y: gi.Y, Tier: gi.Tier,
			})
		}
	}
	sort.Slice(snap.Items, func(i, j int) bool { return snap.Items[i].ID < snap.Items[j].ID })

	for _, ch := range z.Chests {
		snap.Chests = append(snap.Chests, protocol.ChestView{ID: ch.ID, X: ch.X, Y: ch.Y, Opened: ch.Opened})
	}
	nearCorpseD2 := CorpseInteractRadius * CorpseInteractRadius
	corpseVisR := math.Max(stance.EnemyVisionM, stance.ItemSenseM)
	for _, cp := range z.Corpses {
		d2 := TorusDistSq(viewer.X, viewer.Y, cp.X, cp.Y, MapSize)
		if d2 <= corpseVisR*corpseVisR {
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
				cv.Items = append(cv.Items, protocol.BagItemView{
					Slot: ii, Name: it.Name, Kind: it.Kind, Effect: it.Effect, Stack: it.Stack, Flags: append([]string(nil), it.Flags...), IsEquipment: IsEquipmentKind(it.Kind), IsAmmo: isAmmoKind(it.Kind),
				})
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
		snap.Obstacles = append(snap.Obstacles, protocol.ObstacleView{ID: ob.ID, X: ob.X, Y: ob.Y, W: ob.W, H: ob.H})
	}
	for _, bu := range z.Bushes {
		snap.Bushes = append(snap.Bushes, protocol.ObstacleView{ID: bu.ID, X: bu.X, Y: bu.Y, W: bu.W, H: bu.H})
	}

	maxVisR := stance.EnemyVisionM * WeatherVisionMult(w.Match.WeatherID)
	if viewer.ClubID == 4 && w.isClubWeaponMatched(viewer) {
		maxVisR += 7.5
	}
	for _, p := range z.Projectiles {
		if p.OwnerID == viewer.ID || TorusDistSq(viewer.X, viewer.Y, p.X, p.Y, MapSize) <= maxVisR*maxVisR {
			snap.Projectiles = append(snap.Projectiles, protocol.ProjectileView{
				ID: p.ID, OwnerID: p.OwnerID, Kind: p.Kind, X: p.X, Y: p.Y, VX: p.VX, VY: p.VY,
				TargetX: p.TargetX, TargetY: p.TargetY, LandRadiusM: p.LandRadiusM,
			})
		}
	}
	for _, m := range z.Mines {
		if m.OwnerID == viewer.ID || TorusDistSq(viewer.X, viewer.Y, m.X, m.Y, MapSize) <= senseR2 {
			pct := 1.0
			if m.ArmTotal > 0 {
				pct = 1.0 - m.ArmLeft/m.ArmTotal
			}
			snap.Mines = append(snap.Mines, protocol.MineView{
				ID: m.ID, OwnerID: m.OwnerID, X: m.X, Y: m.Y, Armed: m.ArmLeft == 0, ArmPct: pct, RadiusM: m.RadiusM,
			})
		}
	}
	for _, s := range z.Slashes {
		snap.Slashes = append(snap.Slashes, protocol.SlashView{
			ID: s.ID, OwnerID: s.OwnerID, Kind: s.Kind, X: s.X, Y: s.Y, Yaw: s.Yaw, RadiusM: s.RadiusM, WidthM: s.WidthM, ArcDeg: s.ArcDeg, TTL: s.TTL,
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
		snap.Inventory = append(snap.Inventory, protocol.BagItemView{
			Slot: i + 2, Name: it.Name, Kind: it.Kind, Effect: it.Effect, Stack: it.Stack, Flags: append([]string(nil), it.Flags...), IsEquipment: IsEquipmentKind(it.Kind), IsAmmo: isAmmoKind(it.Kind),
		})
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
	prof, ok := w.gd.Weapons.Profiles[wepKey]
	if !ok {
		prof = w.gd.Weapons.Profiles["WN"]
	}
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
		EnemyVisionM:   stance.EnemyVisionM * WeatherVisionMult(w.Match.WeatherID),
		ItemSenseM:    stance.ItemSenseM,
		SectorBonusM:  sectorBonus,
		SectorHalfDeg: sectorHalf,
		DetectRadiusM: detRadius,
		SuperArmor:    a.IsCharging || (matched && a.ClubID == 1 && a.AttackWindup > 0),
		Invulnerable:  a.PhaseLeft > 0 || isTeleportInvuln(a),
		Stealth:       a.IsStealthing || a.PhaseLeft > 0,
		Sprinting:     a.IsSprinting,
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

	if isSelf {
		view.HP = a.HP
		view.MaxHP = a.MaxHP
		view.SP = a.SP
		view.MaxSP = a.MaxSP
		view.Att = w.effectiveAtt(a)
		view.Def = w.effectiveDef(a)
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
		view.RecoilFXKind = a.RecoilFXKind
		view.RecoilFXLeft = a.RecoilFXLeft
		view.GunButtReady = (wepKey == "WG" || wepKey == "WJ") && a.MagAmmo <= 0 && a.ReloadLeft == 0 && w.findCompatibleAmmoSlot(a, wepKey) < 0
		if z := w.zones[a.MapID]; z != nil {
			view.InShopMap = z.Meta.IsShop
		}
		for _, slot := range []string{"weapon", "body", "head", "arm", "foot", "accessory"} {
			if eq := a.Equipment[slot]; eq != nil {
				view.Equipment = append(view.Equipment, protocol.EquipSlotView{
					Slot: slot, Name: eq.Name, Kind: eq.Kind, Effect: eq.Effect, Stack: eq.Stack, Flags: append([]string(nil), eq.Flags...),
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

func isTeleportInvuln(a *Actor) bool {
	return a.TeleportActive && a.TeleportLeft <= 2.0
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
