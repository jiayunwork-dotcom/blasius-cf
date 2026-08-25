package thickness

import (
	"math"
	"testing"
)

func TestRatioWithinTol(t *testing.T) {
	if !RatioWithinTol(10, 1.5e-5, 1, 1e-6) {
		t.Error("ratio should be within tol")
	}
}

func TestDisplacementMillimetres(t *testing.T) {
	mm := DisplacementMillimetres(10, 1.5e-5, 1)
	if mm <= 0 {
		t.Error("displacement must be positive")
	}
}

func TestCoefficientsRatio(t *testing.T) {
	d, m := Coefficients()
	if math.Abs(d/m-PinnedRatio()) > 1e-6 {
		t.Errorf("coeff ratio = %g, want %g", d/m, PinnedRatio())
	}
}

func TestDeriveRatio(t *testing.T) {
	if math.Abs(DeriveRatio()-2.591867) > 1e-4 {
		t.Errorf("DeriveRatio = %g", DeriveRatio())
	}
}
