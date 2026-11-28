package engine

import "math"

const (
	// MapSize is the torus width and height in meters (60m x 60m).
	MapSize = 60.0
	// BaseMoveSpeed is the unbuffed baseline movement speed in m/s.
	BaseMoveSpeed = 3.0
	// GridCellSize divides each 60m x 60m map into a 6x6 uniform spatial hash grid.
	GridCellSize = 10.0
	GridCols     = 6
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
