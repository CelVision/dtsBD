package engine

import (
	"math"

	"dts2d/internal/config"
)

func obstacleBlocksVision(ob config.RectObstacle) bool {
	return ob.Kind == "wall" || ob.Kind == "pillar"
}

func obstacleBlocksBlast(ob config.RectObstacle) bool {
	return ob.Kind == "wall" || ob.Kind == "pillar"
}

// segmentHitsRectTorus tests the directed torus segment (x1,y1) -> (x1+dx, y1+dy)
// over parameter t in [tMin, tMax] against axis-aligned rectangle ob using slab intersection.
func segmentHitsRectTorus(x1, y1, dx, dy float64, ob config.RectObstacle, tMin, tMax float64) bool {
	if ob.W <= 0 || ob.H <= 0 {
		return false
	}
	cx := WrapDelta(ob.X+ob.W*0.5-x1, MapSize)
	cy := WrapDelta(ob.Y+ob.H*0.5-y1, MapSize)
	halfW := ob.W * 0.5
	halfH := ob.H * 0.5
	rx0, rx1 := cx-halfW, cx+halfW
	ry0, ry1 := cy-halfH, cy+halfH

	const eps = 1e-9
	if math.Abs(dx) < eps {
		if 0 < rx0 || 0 > rx1 {
			return false
		}
	} else {
		invX := 1.0 / dx
		tx0 := rx0 * invX
		tx1 := rx1 * invX
		if tx0 > tx1 {
			tx0, tx1 = tx1, tx0
		}
		if tx0 > tMin {
			tMin = tx0
		}
		if tx1 < tMax {
			tMax = tx1
		}
		if tMin > tMax {
			return false
		}
	}

	if math.Abs(dy) < eps {
		if 0 < ry0 || 0 > ry1 {
			return false
		}
	} else {
		invY := 1.0 / dy
		ty0 := ry0 * invY
		ty1 := ry1 * invY
		if ty0 > ty1 {
			ty0, ty1 = ty1, ty0
		}
		if ty0 > tMin {
			tMin = ty0
		}
		if ty1 < tMax {
			tMax = ty1
		}
		if tMin > tMax {
			return false
		}
	}

	return tMin <= tMax
}

func segmentBlockedByVisionWall(z *MapZone, x1, y1, x2, y2 float64) bool {
	if z == nil || len(z.Obstacles) == 0 {
		return false
	}
	dx := WrapDelta(x2-x1, MapSize)
	dy := WrapDelta(y2-y1, MapSize)
	if dx*dx+dy*dy < 1e-6 {
		return false
	}
	for _, ob := range z.Obstacles {
		if !obstacleBlocksVision(ob) {
			continue
		}
		if segmentHitsRectTorus(x1, y1, dx, dy, ob, 0.01, 0.99) {
			return true
		}
	}
	return false
}

func segmentBlockedByBlastWall(z *MapZone, x1, y1, x2, y2 float64) bool {
	if z == nil || len(z.Obstacles) == 0 {
		return false
	}
	dx := WrapDelta(x2-x1, MapSize)
	dy := WrapDelta(y2-y1, MapSize)
	if dx*dx+dy*dy < 1e-6 {
		return false
	}
	for _, ob := range z.Obstacles {
		if !obstacleBlocksBlast(ob) {
			continue
		}
		if segmentHitsRectTorus(x1, y1, dx, dy, ob, 0.01, 0.99) {
			return true
		}
	}
	return false
}
