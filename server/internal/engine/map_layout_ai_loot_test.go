package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func rectOverlapsBox(ax, ay, aw, ah, bx, by, bw, bh float64) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}

func pointInsideRectMargin(px, py, rx, ry, rw, rh, margin float64) bool {
	return px >= rx-margin && px <= rx+rw+margin && py >= ry-margin && py <= ry+rh+margin
}

func shortAngleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2*math.Pi)
	if d < 0 {
		d += 2 * math.Pi
	}
	return math.Abs(d - math.Pi)
}

func TestBiomeMapLayoutsInvariants(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	seenBiomes := make(map[string]int)
	for _, m := range gd.Maps {
		if m.ID == 99 {
			continue
		}
		biome := BiomeForMapID(m.ID)
		if biome == "" {
			t.Fatalf("map %d returned empty biome", m.ID)
		}
		seenBiomes[biome]++
		sp := BuildDefaultMapSpatial(ActiveMapMeta{ID: m.ID, Name: m.Name, Tag: m.Tag})
		if len(sp.Obstacles) == 0 {
			t.Fatalf("map %d (%s) expected obstacles from biome %s", m.ID, m.Name, biome)
		}
		if len(sp.Scenery) == 0 {
			t.Fatalf("map %d (%s) expected scenery from biome %s", m.ID, m.Name, biome)
		}
		if len(sp.ChestPoints) < 2 {
			t.Fatalf("map %d (%s) expected >=2 chestPoints, got %d", m.ID, m.Name, len(sp.ChestPoints))
		}
		for _, o := range sp.Obstacles {
			if o.X < 0 || o.Y < 0 || o.X+o.W > MapSize+0.01 || o.Y+o.H > MapSize+0.01 {
				t.Fatalf("map %d obstacle %s out of bounds: %+v", m.ID, o.ID, o)
			}
			// Center spawn zone [35..55, 35..55] must stay obstacle-free.
			if rectOverlapsBox(o.X, o.Y, o.W, o.H, 35, 35, 20, 20) {
				t.Fatalf("map %d obstacle %s intersects center [35..55, 35..55]: %+v", m.ID, o.ID, o)
			}
			// Ensure map 0 test probes stay open.
			if m.ID == 0 {
				if rectOverlapsBox(o.X, o.Y, o.W, o.H, 29.5, 29.5, 3.0, 1.5) {
					t.Fatalf("map 0 obstacle %s blocks (30..32, 30): %+v", o.ID, o)
				}
				if pointInsideRectMargin(44, 18, o.X, o.Y, o.W, o.H, 0.4) {
					t.Fatalf("map 0 obstacle %s blocks (44, 18): %+v", o.ID, o)
				}
			}
		}
		for _, cp := range sp.ChestPoints {
			if cp.X < 1 || cp.X > MapSize-1 || cp.Y < 1 || cp.Y > MapSize-1 {
				t.Fatalf("map %d chestPoint out of bounds: %+v", m.ID, cp)
			}
			for _, o := range sp.Obstacles {
				if pointInsideRectMargin(cp.X, cp.Y, o.X, o.Y, o.W, o.H, 0.35) {
					t.Fatalf("map %d chestPoint %+v overlaps obstacle %s (%+v)", m.ID, cp, o.ID, o)
				}
			}
		}
		if m.ID == 0 {
			foundNorthBush := false
			for _, b := range sp.Bushes {
				if b.ID == "m0_bush_n" && b.X == 42 && b.Y == 12 && b.W == 6 && b.H == 4.5 {
					foundNorthBush = true
				}
			}
			if !foundNorthBush {
				t.Fatalf("map 0 missing canonical m0_bush_n at (42,12,6,4.5)")
			}
		}
	}
	if len(seenBiomes) < 7 {
		t.Fatalf("expected all 7 visual biomes covered across maps, got %d (%v)", len(seenBiomes), seenBiomes)
	}
}

func TestStratifiedLootEvenDistribution(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// Standard mode has the full multi-zone world where map_99 stratified distribution spreads across open maps.
	w := NewSimWorld(gd)
	eligibleMaps := 0
	populatedMaps := 0
	multiSectorMaps := 0
	for _, mid := range w.ActiveMapIDs() {
		z := w.zones[mid]
		if z == nil || z.Meta.Restricted {
			continue
		}
		eligibleMaps++
		totalItems := len(z.Items)
		for _, ch := range z.Chests {
			totalItems += len(ch.Items)
		}
		if totalItems == 0 {
			continue
		}
		populatedMaps++
		sectors := make(map[int]int)
		for _, gi := range z.Items {
			sx := int(gi.X / 15.0)
			sy := int(gi.Y / 15.0)
			sectors[sy*6+sx]++
		}
		if len(z.Items) >= 4 && len(sectors) >= 3 {
			multiSectorMaps++
		}
	}
	if populatedMaps < eligibleMaps || eligibleMaps < 8 {
		t.Fatalf("expected stratified loot spread across all eligible maps (%d/%d populated)", populatedMaps, eligibleMaps)
	}
	if multiSectorMaps < eligibleMaps-2 {
		t.Fatalf("expected at least %d/%d maps to have ground loot spread across >=3 distinct 15m sectors, got %d", eligibleMaps-2, eligibleMaps, multiSectorMaps)
	}

	// Quick mode opens a smaller map set; verify every eligible map in quick mode gets loot too.
	wq := NewSimWorldWithMode(gd, 777, "quick")
	qEligible, qPopulated := 0, 0
	for _, mid := range wq.ActiveMapIDs() {
		z := wq.zones[mid]
		if z == nil || z.Meta.Restricted || z.Meta.IsShop {
			continue
		}
		qEligible++
		cnt := len(z.Items)
		for _, ch := range z.Chests {
			cnt += len(ch.Items)
		}
		if cnt > 0 {
			qPopulated++
		}
	}
	if qPopulated < qEligible {
		t.Fatalf("quick mode expected every open map populated, got %d/%d", qPopulated, qEligible)
	}
}

func TestNpcAIAntiTwitchAndObstacleSteering(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorld(gd)

	// Record initial AimYaw and patrol velocity vectors for all alive Map 0 bots.
	type track struct {
		prevYaw float64
		prevVX  float64
		prevVY  float64
		flips   int
	}
	tracked := make(map[uint64]*track)
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			tracked[a.ID] = &track{prevYaw: a.AimYaw}
		}
	}
	if len(tracked) == 0 {
		t.Fatalf("expected Map 0 to spawn at least 1 bot")
	}

	maxYawStepAllowed := 6.5*Dt + 0.12
	for tick := uint64(1); tick <= 180; tick++ {
		w.Step(tick)
		for id, tr := range tracked {
			a := w.actors[id]
			if a == nil || !a.Alive || a.MapID != 0 {
				continue
			}
			// 1. AimYaw must be slew-limited rather than snapping abruptly every tick.
			if dyaw := shortAngleDiff(a.AimYaw, tr.prevYaw); dyaw > maxYawStepAllowed {
				t.Fatalf("tick %d bot %d (%s) AimYaw jumped by %.3f rad (> %.3f max)", tick, id, a.Name, dyaw, maxYawStepAllowed)
			}
			tr.prevYaw = a.AimYaw

			// 2. SmoothMove must not rapidly oscillate 180 degrees back-and-forth while patrolling.
			if a.NPC != nil && a.NPC.AggroTargetID == 0 {
				vx, vy := a.NPC.SmoothMoveX, a.NPC.SmoothMoveY
				spNow := math.Hypot(vx, vy)
				spPrev := math.Hypot(tr.prevVX, tr.prevVY)
				if spNow > 0.35 && spPrev > 0.35 {
					dot := (vx*tr.prevVX + vy*tr.prevVY) / (spNow * spPrev)
					if dot < -0.92 {
						tr.flips++
					}
				}
				tr.prevVX, tr.prevVY = vx, vy
			}

			// 3. Bots must never penetrate solid obstacles.
			z := w.zones[a.MapID]
			if circleHitsAnyObstacle(z, a.X, a.Y, a.RadiusM*0.75) {
				t.Fatalf("tick %d bot %d (%s) overlapped obstacle at (%.2f, %.2f)", tick, id, a.Name, a.X, a.Y)
			}
		}
	}
	for id, tr := range tracked {
		if tr.flips > 3 {
			t.Fatalf("bot %d exhibited %d excessive 180-deg patrol flips in 180 ticks", id, tr.flips)
		}
	}
}
