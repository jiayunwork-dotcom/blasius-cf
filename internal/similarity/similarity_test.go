package similarity

import (
	"math"
	"testing"
)

func TestWallShearConstantValue(t *testing.T) {
	const want = 0.332
	if math.Abs(WallShearConstant-want) > 1e-12 {
		t.Errorf("WallShearConstant = %g, want %g", WallShearConstant, want)
	}
}

func TestMomentumCoefficientIsTwiceWall(t *testing.T) {
	if MomentumCoefficient() < WallShearConstant {
		t.Error("momentum coefficient must exceed wall gradient")
	}
	if math.Abs(MomentumCoefficient()-2*WallShearConstant) > 1e-12 {
		t.Error("momentum coefficient must equal 2*f''(0)")
	}
}

func TestThicknessRatioPinned(t *testing.T) {
	if math.Abs(ThicknessRatio-2.591867) > 1e-4 {
		t.Errorf("ThicknessRatio = %g, want ~2.5913", ThicknessRatio)
	}
}

func TestEtaScale(t *testing.T) {
	U, nu, x := 1.0, 1.0, 1.0
	eta := Eta(x, U, nu, x)
	if math.Abs(eta-1.0) > 1e-9 {
		t.Errorf("eta = %g, want 1", eta)
	}
}

func TestSqrtUOverNuX(t *testing.T) {
	v := SqrtUOverNuX(4, 1, 1)
	if math.Abs(v-2.0) > 1e-9 {
		t.Errorf("scale = %g, want 2", v)
	}
}
