package engine

import (
	"math"
	"testing"

	"dts2d/internal/protocol"
)

func TestOrderedInputQueueAndAckIsolation(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	w.Match.WeatherID = 2

	pID := w.AddPlayer("queueRunner", "f_0.gif", 4)
	p := w.actors[pID]
	if p == nil {
		t.Fatalf("expected player actor")
	}
	p.MapID = 0
	p.Equipment["weapon"] = nil
	p.StanceIdx = 1 // combat (1.0x)
	w.zones[p.MapID].Obstacles = nil
	w.zones[p.MapID].Traps = nil
	p.X, p.Y = 30.0, 30.0

	// 1. Burst 3 sequenced inputs (1, 2, 3) arriving in one network burst before stepping.
	w.SetInput(pID, protocol.InputFrame{Seq: 1, MoveX: 1})
	w.SetInput(pID, protocol.InputFrame{Seq: 2, MoveX: 1})
	w.SetInput(pID, protocol.InputFrame{Seq: 3, MoveX: 1})

	// Step tick 1: consumes Seq=1 only; snapshot must ack 1 (not 3).
	w.Step(1)
	snap1, _, ok := w.BuildSnapshotFor(1, pID)
	if !ok {
		t.Fatalf("BuildSnapshotFor tick 1 failed")
	}
	if snap1.LastInputSq != 1 {
		t.Fatalf("expected LastInputSq=1 after 1 tick, got %d", snap1.LastInputSq)
	}

	// Simulate an unsimulated Seq=4 arriving BETWEEN Step(1) and BuildSnapshotFor!
	w.SetInput(pID, protocol.InputFrame{Seq: 4, MoveX: 1})
	snap1After, _, _ := w.BuildSnapshotFor(1, pID)
	if snap1After.LastInputSq != 1 {
		t.Fatalf("unsimulated Seq=4 leaked into LastInputSq: got %d", snap1After.LastInputSq)
	}

	// Step remaining 3 ticks -> processes 2, 3, 4 cleanly 1:1.
	w.Step(2)
	w.Step(3)
	w.Step(4)
	snap4, _, _ := w.BuildSnapshotFor(4, pID)
	if snap4.LastInputSq != 4 {
		t.Fatalf("expected LastInputSq=4 after 4 ticks, got %d", snap4.LastInputSq)
	}
	expectedX := 30.0 + (gd.Clubs.BaseMoveSpeedMps+gd.Weapons.Profiles["WN"].MoveSpeedAdd)*Dt*4.0
	if math.Abs(p.X-expectedX) > 1e-4 {
		t.Fatalf("expected exact 4-tick displacement X=%.5f, got %.5f", expectedX, p.X)
	}

	// 2. Empty queue tick (transient WAN gap) must NOT double-move sequenced player.
	xBeforeGap := p.X
	w.Step(5)
	if math.Abs(p.X-xBeforeGap) > 1e-6 {
		t.Fatalf("expected empty queue gap tick to hold position %.5f, moved to %.5f", xBeforeGap, p.X)
	}

	// 3. Reconnect/resume resets sequence epoch so Seq=1 on new client session is accepted.
	w.SetInput(pID, protocol.InputFrame{Seq: 12, MoveX: 1})
	w.Step(6)
	w.MarkPlayerDisconnected(pID)
	w.MarkPlayerReconnected(pID)
	xAtReconnect := p.X
	w.SetInput(pID, protocol.InputFrame{Seq: 1, MoveX: 1})
	w.Step(7)
	snap7, _, _ := w.BuildSnapshotFor(7, pID)
	if snap7.LastInputSq != 1 {
		t.Fatalf("expected reconnected Seq=1 to be acked, got %d", snap7.LastInputSq)
	}
	if p.X <= xAtReconnect {
		t.Fatalf("expected player to move after reconnect Seq=1")
	}
}
