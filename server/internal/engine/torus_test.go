package engine_test

import (
	"math"
	"testing"

	"dts2d/internal/engine"
)

func TestTorusMath(t *testing.T) {
	if got := engine.WrapCoord(62.5, engine.MapSize); math.Abs(got-2.5) > 1e-9 {
		t.Fatalf("WrapCoord(62.5, 60) = %v, want 2.5", got)
	}
	if got := engine.WrapCoord(-3.0, engine.MapSize); math.Abs(got-57.0) > 1e-9 {
		t.Fatalf("WrapCoord(-3, 60) = %v, want 57", got)
	}
	if got := engine.WrapDelta(58.0-2.0, engine.MapSize); math.Abs(got-(-4.0)) > 1e-9 {
		t.Fatalf("WrapDelta(56, 60) = %v, want -4", got)
	}
	if got := engine.TorusDistSq(59.0, 59.0, 1.0, 1.0, engine.MapSize); math.Abs(got-8.0) > 1e-9 {
		t.Fatalf("TorusDistSq cross-corner = %v, want 8", got)
	}
}
