package engine

import "dts2d/internal/config"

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
// 2 initial restricted zones + 3 added per stage * 3 stages = 11 total -> forced ending.
func QuickModeRules() MatchRules {
	return MatchRules{
		Mode:                "quick",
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
	Disconnected      bool
	AwayInLobby       bool
	DisconnectLeftSec float64
	DamageDealt       int
	DamageTaken       int
	SurvivalSec       float64
	Eliminated        bool
	CustomVars        map[string]any // Mirroring legacy player JSON clbpara
}

// NPCRuntime isolates AI/aggro/boss-choreography state from base Actor combat structs.
type NPCRuntime struct {
	TypeID        int
	DefID         int
	Evolved       bool
	BossPhase     int
	AggroTargetID uint64
	AggroTimer    float64
	HomeX, HomeY  float64
	CustomVars    map[string]any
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
