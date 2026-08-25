package similarity

import (
	"math"
	"testing"
)

func TestSolveReturnsWallGradient(t *testing.T) {
	r := Solve(0.332, 6.0, 2000)
	if math.Abs(r.Fpp0-0.332) > 1e-9 {
		t.Errorf("Fpp0 = %g, want 0.332", r.Fpp0)
	}
}

func TestWallGradientByShootingRecoversConstant(t *testing.T) {
	beta := WallGradientByShooting(8.0, 1e-4)
	if math.Abs(beta-WallShearConstant) > 1e-2 {
		t.Errorf("shooting beta = %g, want ~%g", beta, WallShearConstant)
	}
}

func TestSolveVelocityApproachesOne(t *testing.T) {
	r := Solve(0.332057, 8.0, 4000)
	fpEnd := r.FpOverEta[len(r.FpOverEta)-1]
	if fpEnd < 0.99 {
		t.Errorf("far-field u/U = %g, should approach 1", fpEnd)
	}
}

func TestRelateConstants(t *testing.T) {
	if math.Abs(LocalCfCoefficientFromConstant()-2*WallShearConstant) > 1e-12 {
		t.Error("local cf from constant mismatch")
	}
	if math.Abs(PlateCfCoefficientFromConstant()-4*WallShearConstant) > 1e-12 {
		t.Error("plate cf from constant mismatch")
	}
	if math.Abs(ReynoldsOfEtaGrowth(10, 1.5e-5, 1)-math.Sqrt(10.0/1.5e-5)) > 1e-6 {
		t.Error("reynolds of eta growth mismatch")
	}
}

func TestCoefficientsFamily(t *testing.T) {
	if math.Abs(LocalCfCoefficient-2*WallShearConstant) > 1e-12 {
		t.Error("local cf coefficient mismatch")
	}
	if math.Abs(PlateCfCoefficient-4*WallShearConstant) > 1e-12 {
		t.Error("plate cf coefficient mismatch")
	}
	if math.Abs(RatioFromCoefficients()-ThicknessRatio) > 1e-6 {
		t.Errorf("ratio from coeffs = %g, want %g", RatioFromCoefficients(), ThicknessRatio)
	}
}
