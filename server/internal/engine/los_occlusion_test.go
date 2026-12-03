package engine

import (
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func loadLOSTestData(t *testing.T) *config.GameData {
	t.Helper()
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	return gd
}

func TestBuildingWallVisionOcclusion(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)

	// Clear map 0 obstacles for deterministic line-of-sight geometry, keep isolated zone actors.
	z := w.zones[0]
	z.Obstacles = []config.RectObstacle{
		{ID: "test_solid_wall", Kind: "wall", Style: "urban_wall", X: 44.5, Y: 40, W: 1.2, H: 10},
	}
	z.Bushes = nil
	z.Smokes = nil

	p1 := w.AddPlayer("viewer", "f_0.gif", 1)
	p2 := w.AddPlayer("enemy_behind_wall", "m_1.gif", 2)
	p3 := w.AddPlayer("teammate_behind_wall", "f_2.gif", 1)

	a1 := w.actors[p1]
	a2 := w.actors[p2]
	a3 := w.actors[p3]
	a1.MapID, a1.X, a1.Y = 0, 42.0, 45.0
	a2.MapID, a2.X, a2.Y = 0, 47.5, 45.0
	a3.MapID, a3.X, a3.Y = 0, 47.5, 46.5
	a1.TeamID = "alpha"
	a3.TeamID = "alpha"
	a2.TeamID = ""

	// Place a ground item, chest, and enemy mine on the opposite side of the solid wall within normal sense radius.
	itemID := w.allocID()
	z.Items[itemID] = &GroundItem{
		ID:   itemID,
		Item: config.ItemSpec{Name: "测试面包", Kind: "HH", Effect: 50, Stack: 1},
		X:    46.5,
		Y:    45.0,
		Tier: "ground",
	}
	z.ItemGrid.Insert(itemID, 46.5, 45.0)
	chestID := w.allocID()
	z.Chests = append(z.Chests, &Chest{
		ID:    chestID,
		Tier:  "small",
		X:     47.0,
		Y:     44.0,
		Items: []config.ItemSpec{{Name: "测试急救包", Kind: "HH", Effect: 100, Stack: 1}},
	})
	mineID := w.allocID()
	z.Mines[mineID] = &Mine{
		ID:      mineID,
		OwnerID: p2,
		X:       46.8,
		Y:       45.5,
		RadiusM: 3.0,
	}

	// Ensure a close NPC placed behind the wall cannot see/aggro viewer through the wall.
	var bot *Actor
	for _, act := range w.actors {
		if act.IsBot && act.Alive && act.MapID == 0 {
			bot = act
			break
		}
	}
	if bot != nil {
		bot.X, bot.Y = 47.2, 45.0
		if bot.NPC != nil {
			bot.NPC.AggroTargetID = 0
			bot.NPC.AggroTimer = 0
		}
	}

	w.Step(1)

	snap, _, ok := w.BuildSnapshotFor(1, p1)
	if !ok {
		t.Fatalf("BuildSnapshotFor viewer failed")
	}

	sawEnemy, sawTeammate := false, false
	for _, av := range snap.Actors {
		if av.ID == p2 {
			sawEnemy = true
		}
		if av.ID == p3 {
			sawTeammate = true
		}
	}
	if sawEnemy {
		t.Fatalf("expected enemy across solid wall to be occluded from snapshot")
	}
	if !sawTeammate {
		t.Fatalf("expected teammate across wall to remain visible in snapshot")
	}
	for _, gi := range snap.Items {
		if gi.ID == itemID {
			t.Fatalf("expected ground item across solid wall to be occluded from snapshot")
		}
	}
	for _, ch := range snap.Chests {
		if ch.ID == chestID {
			t.Fatalf("expected chest across solid wall to be occluded from snapshot")
		}
	}
	for _, m := range snap.Mines {
		if m.ID == mineID {
			t.Fatalf("expected enemy mine across solid wall to be occluded from snapshot")
		}
	}
	if bot != nil && bot.NPC != nil && bot.NPC.AggroTargetID == p1 {
		t.Fatalf("expected NPC behind wall NOT to aggro player across wall")
	}

	// Pickup across solid wall must also be refused.
	w.PickupGroundItem(p1, itemID, 0)
	if z.Items[itemID] == nil {
		t.Fatalf("expected PickupGroundItem across solid wall to be blocked")
	}

	// Changing obstacle Kind from "wall" to low "cover" must restore line of sight.
	z.Obstacles[0].Kind = "cover"
	snapCover, _, _ := w.BuildSnapshotFor(2, p1)
	sawEnemyWithCover := false
	sawItemWithCover := false
	for _, av := range snapCover.Actors {
		if av.ID == p2 {
			sawEnemyWithCover = true
		}
	}
	for _, gi := range snapCover.Items {
		if gi.ID == itemID {
			sawItemWithCover = true
		}
	}
	if !sawEnemyWithCover || !sawItemWithCover {
		t.Fatalf("expected low cover NOT to block vision (enemy=%v item=%v)", sawEnemyWithCover, sawItemWithCover)
	}
}

func TestWallSplashAndExplosionOcclusion(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Obstacles = []config.RectObstacle{
		{ID: "blast_wall", Kind: "wall", Style: "urban_wall", X: 21.5, Y: 14, W: 1.2, H: 12},
	}
	z.Bushes = nil

	ownerID := w.AddPlayer("demoman", "m_0.gif", 4) // WG / WD tester
	sameSideID := w.AddPlayer("same_side", "f_1.gif", 1)
	behindWallID := w.AddPlayer("behind_wall", "m_2.gif", 1)

	owner := w.actors[ownerID]
	sameSide := w.actors[sameSideID]
	behindWall := w.actors[behindWallID]

	setupActors := func() {
		owner.MapID, owner.Alive, owner.X, owner.Y, owner.HP, owner.MaxHP = 0, true, 16.0, 20.0, 5000, 5000
		sameSide.MapID, sameSide.Alive, sameSide.X, sameSide.Y, sameSide.HP, sameSide.MaxHP = 0, true, 18.5, 20.0, 5000, 5000
		behindWall.MapID, behindWall.Alive, behindWall.X, behindWall.Y, behindWall.HP, behindWall.MaxHP = 0, true, 23.5, 20.0, 5000, 5000
		sameSide.Equipment["body"] = nil
		behindWall.Equipment["body"] = nil
		sameSide.PhaseLeft = 0
		behindWall.PhaseLeft = 0
		sameSide.TeleportActive = false
		behindWall.TeleportActive = false
		owner.Proficiencies = map[string]int{"WP": 500, "WK": 500, "WG": 500, "WD": 500, "WF": 500}
		w.Step(1)
	}

	// 1. WD mine blast at (20, 20), radius 5.5m (wall at X=21.5..22.7 sits between blast and behindWall)
	setupActors()
	w.mu.Lock()
	w.executeBlastWaveLocked(z, owner, ownerID, []detonateMineEntry{
		{WeaponKey: "WD", DmgMult: 1.5, X: 20.0, Y: 20.0, Rad: 5.5, SrcLabel: "地雷测试"},
	}, nil, 0)
	w.mu.Unlock()
	if sameSide.HP >= 5000 || behindWall.HP != 5000 {
		t.Fatalf("WD blast wall occlusion failed: sameSideHP=%d behindWallHP=%d", sameSide.HP, behindWall.HP)
	}

	// 2. WF barrage blast at (20, 20), radius 5.5m
	setupActors()
	w.mu.Lock()
	w.detonateBarragePointLocked(z, owner, 20.0, 20.0, 5.5, "#38bdf8", CombatOpts{WeaponKey: "WF", DmgMult: 1.5, SourceLabel: "灵力爆破"}, nil)
	w.mu.Unlock()
	if sameSide.HP >= 5000 || behindWall.HP != 5000 {
		t.Fatalf("WF barrage blast wall occlusion failed: sameSideHP=%d behindWallHP=%d", sameSide.HP, behindWall.HP)
	}

	// 3. WG cannon shell colliding against wall face explodes on same side without penetrating wall
	setupActors()
	w.mu.Lock()
	pID := w.allocID()
	z.Projectiles[pID] = &Projectile{
		ID:          pID,
		OwnerID:     ownerID,
		Kind:        "cannon",
		WeaponKey:   "WG",
		DmgMult:     1.6,
		X:           20.9,
		Y:           20.0,
		VX:          30.0, // Next step crosses X=21.5 into wall, rewinding blast center to 20.9
		VY:          0,
		DistLeft:    20,
		MaxRangeM:   20,
		LandRadiusM: 5.0,
		Lobbed:      true,
	}
	w.stepProjectiles(z)
	w.mu.Unlock()
	if sameSide.HP >= 5000 || behindWall.HP != 5000 {
		t.Fatalf("cannon wall impact occlusion failed: sameSideHP=%d behindWallHP=%d", sameSide.HP, behindWall.HP)
	}

	// 4. Melee arc cleave from (20.2, 20) aiming east cannot pass through wall at 21.5
	setupActors()
	owner.X, owner.Y, owner.AimYaw = 20.2, 20.0, 0
	sameSide.X, sameSide.Y = 21.0, 20.2
	behindWall.X, behindWall.Y = 23.2, 20.0
	w.Step(2)
	w.mu.Lock()
	w.performMeleeArc(z, owner, 3.8, 120, "slash", CombatOpts{WeaponKey: "WK", DmgMult: 1.2, SourceLabel: "斩击测试"})
	w.mu.Unlock()
	if sameSide.HP >= 5000 || behindWall.HP != 5000 {
		t.Fatalf("melee wall occlusion failed: sameSideHP=%d behindWallHP=%d", sameSide.HP, behindWall.HP)
	}

	// 5. Low cover does NOT block blast splash
	z.Obstacles[0].Kind = "cover"
	setupActors()
	w.mu.Lock()
	w.executeBlastWaveLocked(z, owner, ownerID, []detonateMineEntry{
		{WeaponKey: "WD", DmgMult: 1.5, X: 20.0, Y: 20.0, Rad: 5.5, SrcLabel: "低掩体溅射"},
	}, nil, 0)
	w.mu.Unlock()
	if sameSide.HP >= 5000 || behindWall.HP >= 5000 {
		t.Fatalf("expected low cover NOT to block blast splash: sameSideHP=%d behindWallHP=%d", sameSide.HP, behindWall.HP)
	}

	// Keep unused protocol import satisfied if needed
	_ = protocol.ActionAttack
}
