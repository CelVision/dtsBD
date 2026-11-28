package engine_test

import (
	"math"
	"testing"

	"dts2d/internal/engine"
)

func TestTorusMath(t *testing.T) {
	if got := engine.WrapCoord(92.5, engine.MapSize); math.Abs(got-2.5) > 1e-9 {
		t.Fatalf("WrapCoord(92.5, 90) = %v, want 2.5", got)
	}
	if got := engine.WrapCoord(-3.0, engine.MapSize); math.Abs(got-87.0) > 1e-9 {
		t.Fatalf("WrapCoord(-3, 90) = %v, want 87", got)
	}
	if got := engine.WrapDelta(88.0-2.0, engine.MapSize); math.Abs(got-(-4.0)) > 1e-9 {
		t.Fatalf("WrapDelta(86, 90) = %v, want -4", got)
	}
	if got := engine.TorusDistSq(89.0, 89.0, 1.0, 1.0, engine.MapSize); math.Abs(got-8.0) > 1e-9 {
		t.Fatalf("TorusDistSq cross-corner = %v, want 8", got)
	}
}
