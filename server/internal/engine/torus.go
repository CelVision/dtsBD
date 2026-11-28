package engine

import "math"

const (
	// MapSize is the torus width and height in meters (90m x 90m).
	MapSize = 90.0
	// MapCenter is the center coordinate along each axis (45.0m).
	MapCenter = MapSize * 0.5
	// BaseMoveSpeed is the unbuffed baseline movement speed in m/s.
	BaseMoveSpeed = 3.0
	// GridCellSize divides each 90m x 90m map into a 9x9 uniform spatial hash grid.
	GridCellSize = 10.0
	GridCols     = 9
)

// WrapCoord wraps v into [0, size).
func WrapCoord(v, size float64) float64 {
	if size <= 0 {
		return v
	}
	r := math.Mod(v, size)
	if r < 0 {
		r += size
	}
	return r
}

// WrapDelta computes the shortest signed delta on a 1D ring of length size in (-size/2, size/2].
func WrapDelta(delta, size float64) float64 {
	if size <= 0 {
		return delta
	}
	half := size * 0.5
	for delta > half {
		delta -= size
	}
	for delta <= -half {
		delta += size
	}
	return delta
}

// TorusDistSq returns the squared shortest distance between (x1, y1) and (x2, y2) on a size x size torus.
func TorusDistSq(x1, y1, x2, y2, size float64) float64 {
	dx := WrapDelta(x1-x2, size)
	dy := WrapDelta(y1-y2, size)
	return dx*dx + dy*dy
}
