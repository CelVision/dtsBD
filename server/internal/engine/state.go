package engine

import (
	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// MatchPhase tracks the lifecycle state of a room's match (mirroring legacy $gamestate).
type MatchPhase string

const (
	MatchPhaseActive MatchPhase = "active" // 0禁 / 1禁
	MatchPhaseCombo  MatchPhase = "combo"  // 2禁+ 连斗/死斗
	MatchPhaseEnded  MatchPhase = "ended"  // 对局结束（全图禁区封闭或胜负已定）
)

// MatchRules configures the map restriction cadence and ending thresholds for a match mode.
type MatchRules struct {
	Mode                string
	InitialRestricted   int
	AreaAdd             int
	MaxRestrictStages   int
	RestrictIntervalSec float64
}

// QuickModeRules returns the canonical 11-map Quick Mode rule set:
// 2 initial restricted zones + 3 added per stage * 3 stages = 11 total -> forced ending,
// with 10-minute (600s) restriction interval matching legacy gamecfg_2.php ($areahour = 10).
func QuickModeRules() MatchRules {
	return MatchRules{
		Mode:                "quick",
		InitialRestricted:   2,
		AreaAdd:             3,
		MaxRestrictStages:   3,
		RestrictIntervalSec: 600.0,
	}
}

// DemoModeRules returns the isolated developer sandbox rule set (accelerated cadence + dev cheats allowed).
func DemoModeRules() MatchRules {
	return MatchRules{
		Mode:                "demo",
		InitialRestricted:   2,
		AreaAdd:             3,
		MaxRestrictStages:   3,
		RestrictIntervalSec: 240.0,
	}
}

// MatchState holds all match-global variables cleanly separated from per-Actor state.
type MatchState struct {
	Rules           MatchRules
	Phase           MatchPhase
	RestrictStage   int
	RestrictSec     float64
	AreaOrder       []int // Ordered list of map IDs for progressive restriction
	RestrictedCount int   // Number of maps currently closed from the head of AreaOrder
	WeatherID       int
	Hacked          bool
	HackLeftSec     float64

	ValidPlayers int
	AlivePlayers int
	DeadPlayers  int

	HighDamage int
	HighPlayer string

	EndingType   string
	EndingReason string
	WinnerName   string

	Teams map[string]string // teamName -> password
	Vars  map[string]any    // Extensible global event flags (mirroring legacy $gamevars)
}

func (m *MatchState) IsEnded() bool {
	return m.Phase == MatchPhaseEnded
}

func (m *MatchState) NextRestrictMapIDs() []int {
	if m.IsEnded() || m.RestrictedCount >= len(m.AreaOrder) {
		return nil
	}
	end := m.RestrictedCount + m.Rules.AreaAdd
	if end > len(m.AreaOrder) {
		end = len(m.AreaOrder)
	}
	out := make([]int, end-m.RestrictedCount)
	copy(out, m.AreaOrder[m.RestrictedCount:end])
	return out
}

func (m *MatchState) SetVar(key string, val any) {
	if m.Vars == nil {
		m.Vars = make(map[string]any)
	}
	m.Vars[key] = val
}

func (m *MatchState) GetFlag(key string) bool {
	if m.Vars == nil {
		return false
	}
	v, ok := m.Vars[key].(bool)
	return ok && v
}

// PlayerRuntime isolates human-player session/match counters and extensible clbpara vars.
type PlayerRuntime struct {
	UserID            int64
	SessionToken      string
	Gender            string // "m" | "f"
	Motto             string
	KillMsg           string
	LastWord          string
	Disconnected      bool
	AwayInLobby       bool
	DisconnectLeftSec float64
	DamageDealt       int
	DamageTaken       int
	SurvivalSec       float64
	Eliminated        bool
	OpenedVol1Pack    bool
	TrapImmuneLeft    float64
	RadarLeftSec      float64
	RadarMarkers      []protocol.RadarMarkerView
	BgmCombatTag      string
	BgmCombatMapID    int
	BgmCombatLeft     float64
	BgmEventBook      []string
	BgmEventReason    string
	BgmEventLeft      float64
	CustomVars        map[string]any // Mirroring legacy player JSON clbpara
}

// Trap represents either a natural map hazard (TO*) or a player-deployed trap (TN*->TO*).
// Trigger radius is 0.5m (1.0m diameter); discovery radius is 1.3m (3.0m with trap detector).
type Trap struct {
	ID        uint64
	OwnerID   uint64 // 0 for natural map-spawned trap (NPCs never trigger natural traps)
	OwnerName string
	Name      string
	Kind      string
	Effect    int
	X, Y      float64
	RadiusM   float64
	Flags     []string
}

// EntryRollTicket holds server-rolled valid entry starter stats & gear before club/map choice.
type EntryRollTicket struct {
	TicketID   string            `json:"ticketId"`
	RoomID     string            `json:"roomId"`
	UserID     int64             `json:"userId"`
	Gender     string            `json:"gender"`
	Motto      string            `json:"motto,omitempty"`
	KillMsg    string            `json:"killMsg,omitempty"`
	LastWord   string            `json:"lastWord,omitempty"`
	BaseAtt    int               `json:"baseAtt"`
	BaseDef    int               `json:"baseDef"`
	MaxHP      int               `json:"maxHp"`
	MaxSP      int               `json:"maxSp"`
	Exp        int               `json:"exp"`
	Money      int               `json:"money"`
	Weapon     config.ItemSpec   `json:"weapon"`
	Body       config.ItemSpec   `json:"body"`
	Bag        []config.ItemSpec `json:"bag"`
	ExpiresAt  int64             `json:"expiresAt"`
}

// EntryRoomPreviewDTO returns live room map state + rolled starter package for valid confirmation.
type EntryRoomPreviewDTO struct {
	Room        RoomSummary             `json:"room"`
	Ticket      EntryRollTicket         `json:"ticket"`
	Maps        []protocol.MapListEntry `json:"maps"`
	Clubs       []config.ClubSpec       `json:"clubs"`
	StoryLines  []string                `json:"storyLines"`
}

// NPCRuntime isolates AI/aggro/boss-choreography state from base Actor combat structs.
type NPCRuntime struct {
	TypeID         int
	DefID          int
	Evolved        bool
	BossPhase      int
	AggroTargetID  uint64
	AggroTimer     float64
	HomeX, HomeY   float64
	HasIdleTarget  bool
	IdleTargetX    float64
	IdleTargetY    float64
	IdleTargetTTL  float64
	IdlePauseLeft  float64
	IdleScanYaw    float64
	CombatMoveMode int // -1=retreat, 0=hold, 1=advance
	SmoothMoveX    float64
	SmoothMoveY    float64
	SteerAvoidDir  float64
	SteerAvoidLeft float64
	LastX, LastY   float64
	StuckSec       float64
	HasLastPos     bool
	CustomVars     map[string]any
}

var starterWeatherPool = []int{0, 2, 3, 4, 7}

var weatherNames = map[int]string{
	0:  "晴天",
	1:  "大晴",
	2:  "多云",
	3:  "小雨",
	4:  "暴雨",
	5:  "台风",
	6:  "雷雨",
	7:  "下雪",
	8:  "起雾",
	9:  "浓雾",
	10: "瘴气",
	11: "龙卷风",
	12: "暴风雪",
	13: "冰雹",
	14: "离子暴",
	15: "辐射尘",
	16: "臭氧洞",
	17: "极光",
	18: "光玉雨",
}

func WeatherName(id int) string {
	if n, ok := weatherNames[id]; ok {
		return n
	}
	return "晴天"
}

func WeatherVisionMult(id int) float64 {
	switch id {
	case 9: // 浓雾
		return 0.62
	case 8: // 起雾
		return 0.78
	case 4, 5, 6, 12: // 暴雨/台风/雷雨/暴风雪
		return 0.85
	default:
		return 1.0
	}
}

func WeatherAttackFactor(gd *config.GameData, id int) float64 {
	if gd == nil || id < 0 || id >= len(gd.CombatMath.WeatherAttackModifier) {
		return 1.0
	}
	f := 1.0 + float64(gd.CombatMath.WeatherAttackModifier[id])/100.0
	if f < 0.75 {
		return 0.75
	}
	if f > 1.35 {
		return 1.35
	}
	return f
}

func WeatherDefendFactor(gd *config.GameData, id int) float64 {
	if gd == nil || id < 0 || id >= len(gd.CombatMath.WeatherDefendModifier) {
		return 1.0
	}
	f := 1.0 + float64(gd.CombatMath.WeatherDefendModifier[id])/100.0
	if f < 0.75 {
		return 0.75
	}
	if f > 1.35 {
		return 1.35
	}
	return f
}
