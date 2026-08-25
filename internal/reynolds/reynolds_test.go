package reynolds

import (
	"math"
	"testing"
)

func TestLocalReynolds(t *testing.T) {
	got := Local(10, 1.5e-5, 1)
	want := 10.0 / 1.5e-5
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("Local = %g, want %g", got, want)
	}
}

func TestGlobalReynolds(t *testing.T) {
	got := Global(10, 1.5e-5, 0.5)
	want := 10.0 * 0.5 / 1.5e-5
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("Global = %g, want %g", got, want)
	}
}

func TestScaleAndGrowth(t *testing.T) {
	s := Scale(10, 1.5e-5)
	g := Growth(10, 1.5e-5, 1)
	wantScale := math.Sqrt(10.0 / 1.5e-5)
	if math.Abs(s-wantScale) > 1e-6 {
		t.Errorf("Scale = %g, want %g", s, wantScale)
	}
	if math.Abs(g-math.Sqrt(10.0/1.5e-5)) > 1e-6 {
		t.Errorf("Growth = %g", g)
	}
}

func TestDoubleNuHalvesRe(t *testing.T) {
	r1 := Local(10, 1.5e-5, 1)
	r2 := Local(10, 3.0e-5, 1)
	if math.Abs(r2-r1/2) > 1e-3 {
		t.Errorf("doubling nu should halve Re: %g vs %g", r2, r1/2)
	}
}
