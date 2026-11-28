package engine

import "math"

const (
	DisconnectGraceSec = 60.0
	LobbyAfkKillSec    = 900.0
	HistoryRingSize    = 18
	MaxRewindTicks     = 8
)

// ActorHistoryPos captures an authoritative actor position snapshot at a specific tick.
type ActorHistoryPos struct {
	MapID   int
	X, Y    float64
	RadiusM float64
	Alive   bool
}

type historyFrame struct {
	tick   uint64
	actors map[uint64]ActorHistoryPos
}

// PositionHistory maintains a sliding ring buffer of past actor positions for lag compensation.
type PositionHistory struct {
	frames [HistoryRingSize]historyFrame
}

func NewPositionHistory() *PositionHistory {
	return &PositionHistory{}
}

func (h *PositionHistory) Record(tick uint64, actors map[uint64]*Actor) {
	if h == nil || tick == 0 {
		return
	}
	idx := int(tick % HistoryRingSize)
	snap := make(map[uint64]ActorHistoryPos, len(actors))
	for id, a := range actors {
		r := a.RadiusM
		if r <= 0 {
			r = ActorRadius
		}
		snap[id] = ActorHistoryPos{
			MapID:   a.MapID,
			X:       a.X,
			Y:       a.Y,
			RadiusM: r,
			Alive:   a.Alive,
		}
	}
	h.frames[idx] = historyFrame{
		tick:   tick,
		actors: snap,
	}
}

func (h *PositionHistory) Lookup(tick uint64, actorID uint64) (ActorHistoryPos, bool) {
	if h == nil || tick == 0 {
		return ActorHistoryPos{}, false
	}
	idx := int(tick % HistoryRingSize)
	frame := h.frames[idx]
	if frame.tick != tick || frame.actors == nil {
		return ActorHistoryPos{}, false
	}
	pos, ok := frame.actors[actorID]
	return pos, ok
}

// segmentCircleHitTorus checks closest point on directed torus ray segment from (sx, sy) with direction (dx, dy) and length dist.
func segmentCircleHitTorus(sx, sy, dirX, dirY, segLen, cx, cy, r float64) (float64, bool) {
	if segLen <= 0 {
		return 0, false
	}
	relX := WrapDelta(cx-sx, MapSize)
	relY := WrapDelta(cy-sy, MapSize)
	proj := relX*dirX + relY*dirY
	if proj < 0 || proj > segLen+r {
		return 0, false
	}
	clamped := proj
	if clamped > segLen {
		clamped = segLen
	}
	perpX := relX - dirX*clamped
	perpY := relY - dirY*clamped
	if perpX*perpX+perpY*perpY <= r*r {
		return proj, true
	}
	return 0, false
}

// segmentBlockedByObstacle samples along a torus ray up to dist to verify no cover obstacle sits in between.
func segmentBlockedByObstacle(z *MapZone, sx, sy, dirX, dirY, dist float64) bool {
	if z == nil || dist <= 0 {
		return false
	}
	steps := int(math.Ceil(dist / 0.35))
	if steps < 1 {
		steps = 1
	}
	for i := 1; i <= steps; i++ {
		d := dist * (float64(i) / float64(steps))
		px := WrapCoord(sx+dirX*d, MapSize)
		py := WrapCoord(sy+dirY*d, MapSize)
		if pointInsideObstacle(z, px, py) {
			return true
		}
	}
	return false
}
