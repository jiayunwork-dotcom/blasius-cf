package thickness

import (
	"math"
	"testing"
)

func TestRatioPinnedAcrossStations(t *testing.T) {
	for _, x := range []float64{0.1, 1, 10} {
		r := Ratio(10, 1.5e-5, x)
		if math.Abs(r-2.591867) > 1e-6 {
			t.Errorf("x=%g ratio=%g want 2.591867", x, r)
		}
	}
}

func TestDisplacementAndMomentum(t *testing.T) {
	x := 1.0
	d := Displacement(10, 1.5e-5, x)
	tm := Momentum(10, 1.5e-5, x)
	rex := 10.0 / 1.5e-5
	if math.Abs(d-1.721*x/math.Sqrt(rex)) > 1e-9 {
		t.Errorf("delta* = %g", d)
	}
	if math.Abs(tm-0.664*x/math.Sqrt(rex)) > 1e-9 {
		t.Errorf("theta = %g", tm)
	}
}

func TestConsistent(t *testing.T) {
	if !Consistent(2.5911, 1.0, 1e-3) {
		t.Error("should be consistent within tol")
	}
	if Consistent(3.0, 1.0, 1e-3) {
		t.Error("should be inconsistent")
	}
}
