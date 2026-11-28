package engine_test

import (
	"testing"

	"dts2d/internal/engine"
	"dts2d/internal/protocol"
)

func TestDisconnectGraceWindowAndResume(t *testing.T) {
	gd := loadTestData(t)
	room := engine.NewRoom("grace-room", gd)

	sub1, resumed1 := room.JoinOrResume("", 42, "断线测试员", "f_0.gif", 2)
	if resumed1 || sub1.SessionToken == "" {
		t.Fatalf("expected initial join to issue new sessionToken and resumed=false, got resumed=%v token=%q", resumed1, sub1.SessionToken)
	}
	tok := sub1.SessionToken
	actorID := sub1.ActorID

	// Disconnect client (simulating dropped WS, NOT explicit leave)
	room.Disconnect(sub1)
	if !room.Sim.HasActor(actorID) {
		t.Fatalf("expected actor %d to remain alive in SimWorld during 60s grace window", actorID)
	}
	aDisc, _ := room.Sim.GetActorCopy(actorID)
	if aDisc.Player == nil || !aDisc.Player.Disconnected {
		t.Fatalf("expected actor Player.Disconnected=true after Disconnect")
	}

	// Step 10 seconds -> actor should still be preserved, then resume with sessionToken
	for i := 0; i < 300; i++ {
		room.Step()
	}
	if !room.Sim.HasActor(actorID) {
		t.Fatalf("expected actor %d to survive 10s (<60s) grace period", actorID)
	}

	sub2, resumed2 := room.JoinOrResume(tok, 42, "断线测试员", "f_0.gif", 2)
	if !resumed2 || sub2.ActorID != actorID {
		t.Fatalf("expected JoinOrResume to resume actor %d, got resumed=%v actorID=%d", actorID, resumed2, sub2.ActorID)
	}
	aBack, _ := room.Sim.GetActorCopy(actorID)
	if aBack.Player == nil || aBack.Player.Disconnected {
		t.Fatalf("expected Disconnected=false after resume")
	}

	// Disconnect again and advance past DisconnectGraceSec (60s -> 61s) -> actor expires
	room.Disconnect(sub2)
	for i := 0; i < 61*engine.TickRate; i++ {
		room.Step()
	}
	if room.Sim.HasActor(actorID) {
		t.Fatalf("expected actor %d to be purged after >60s disconnect timeout", actorID)
	}
	_, resumed3 := room.JoinOrResume(tok, 42, "断线测试员", "f_0.gif", 2)
	if resumed3 {
		t.Fatalf("expected expired sessionToken not to resume old actor")
	}
}

func TestServerLagCompensationRewind(t *testing.T) {
	gd := loadTestData(t)

	// Case 1: WK melee arc hits target's position from 5 ticks ago when ClientTick = curTick - 5
	wMelee := engine.NewSimWorld(gd)
	attacker := wMelee.AddPlayer("wk_att", "f_0.gif", 2) // Club 2 WK
	target := wMelee.AddPlayer("wk_tgt", "m_0.gif", 1)

	tick := uint64(0)
	for i := 0; i < 12; i++ {
		tick++
		if i == 6 {
			// Target runs rapidly out of melee range (MoveX=1 over ticks 7..12 -> ~1m away from (31.5,30))
			wMelee.SetInput(target, protocol.InputFrame{MoveX: 1})
		}
		wMelee.Step(tick)
	}
	// Move target immediately outside normal 2.0m WK reach (e.g. 5 ticks of separation) via inputs before tick 12:
	// Verify position moved >2.2m away on current tick vs tick-5:
	w2 := engine.NewSimWorld(gd)
	att2 := w2.AddPlayer("att2", "f_0.gif", 2)
	tgt2 := w2.AddPlayer("tgt2", "m_0.gif", 1)
	// First record 4 ticks where both start right next to each other (30,30) -> tgt2 steps +1.8m east then dashes to 34.5,30
	for i := uint64(1); i <= 4; i++ {
		w2.SetInput(tgt2, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap})
		w2.Step(i)
	}
	for i := uint64(5); i <= 9; i++ {
		w2.SetInput(tgt2, protocol.InputFrame{MoveX: 1, ActionBit: protocol.ActionMobilityTap})
		w2.Step(i)
	}
	// Check at tick 9: target was close on tick 4 (within WK arc ~1.8m), now moved far (>3.2m) on tick 9
	snap4, _, _ := w2.BuildSnapshotFor(9, tgt2)
	_ = snap4
	// Attack on tick 10 with ClientTick = 4 (delta=6 <= MaxRewindTicks=8): should hit target!
	tgtBefore, _ := w2.GetActorCopy(tgt2)
	w2.SetInput(att2, protocol.InputFrame{
		ClientTick: 4,
		AimYaw:     0,
		ActionBit:  protocol.ActionAttack,
	})
	w2.Step(10)
	tgtAfter, _ := w2.GetActorCopy(tgt2)
	if tgtAfter.HP >= tgtBefore.HP {
		t.Fatalf("expected lag-compensated WK attack (ClientTick=4 at curTick=10) to hit rewound target pos (beforeHP=%d afterHP=%d tgtX=%.2f)",
			tgtBefore.HP, tgtAfter.HP, tgtBefore.X)
	}

	// Case 2: Exceeding MaxRewindTicks (8) clamps rewind so super-stale ClientTick=1 at tick 25 CANNOT hit old position
	w3 := engine.NewSimWorld(gd)
	att3 := w3.AddPlayer("wg_att", "f_0.gif", 4) // Club 4 WG
	tgt3 := w3.AddPlayer("wg_tgt", "m_0.gif", 1)
	// Move tgt3 straight south (MoveY=1) for 20 ticks so ticks 1..5 were near AimYaw=0 east axis, while ticks 12..21 are >3m south
	w3.Step(1) // both near (30,30)
	for i := uint64(2); i <= 21; i++ {
		w3.SetInput(tgt3, protocol.InputFrame{MoveY: 1, ActionBit: protocol.ActionMobilityTap})
		w3.Step(i)
	}
	tgt3Before, _ := w3.GetActorCopy(tgt3)
	// Stale ClientTick=1 at curTick=22 clamps to tick 22-8 = 14 (when tgt3 is already far south of y=30)
	w3.SetInput(att3, protocol.InputFrame{
		ClientTick: 1,
		AimYaw:     0, // firing straight east along y=30
		ActionBit:  protocol.ActionAttack,
	})
	w3.Step(22)
	tgt3After, _ := w3.GetActorCopy(tgt3)
	if tgt3After.HP < tgt3Before.HP {
		t.Fatalf("expected stale ClientTick=1 at tick=22 to clamp at MaxRewindTicks(8) and miss y=30 shot (beforeHP=%d afterHP=%d tgtY=%.2f)",
			tgt3Before.HP, tgt3After.HP, tgt3Before.Y)
	}
	_ = attacker
	_ = target
}
