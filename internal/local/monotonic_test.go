package local

import (
	"math"
	"testing"
)

func TestCfMonotonicDecreases(t *testing.T) {
	if !CfMonotonic(10, 1.5e-5, 1, 4) {
		t.Error("c_f should decrease with x")
	}
}

func TestDeltaMonotonicIncreases(t *testing.T) {
	if !DeltaMonotonic(10, 1.5e-5, 1, 4) {
		t.Error("delta should increase with x")
	}
}

func TestCfVersusUDoubling(t *testing.T) {
	ratio := CfVersusU(1.5e-5, 1, 10, 20)
	want := math.Sqrt(10.0 / 20.0)
	if math.Abs(ratio-want) > 1e-9 {
		t.Errorf("ratio = %g, want %g", ratio, want)
	}
}

func TestDeltaVersusUDoubling(t *testing.T) {
	ratio := DeltaVersusU(1.5e-5, 1, 10, 20)
	want := math.Sqrt(10.0 / 20.0)
	if math.Abs(ratio-want) > 1e-9 {
		t.Errorf("ratio = %g, want %g", ratio, want)
	}
}

func TestCfVersusNuDoubling(t *testing.T) {
	ratio := CfVersusNu(10, 1, 1.5e-5, 3.0e-5)
	want := math.Sqrt(3.0e-5 / 1.5e-5)
	if math.Abs(ratio-want) > 1e-9 {
		t.Errorf("ratio = %g, want %g", ratio, want)
	}
}

func TestCfPercentMagnitude(t *testing.T) {
	p := CfPercent(10, 1.5e-5, 1)
	if p < 0.01 || p > 1 {
		t.Errorf("c_f percent = %g, expected a few hundredths", p)
	}
}
