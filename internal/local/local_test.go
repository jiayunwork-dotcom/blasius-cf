package local

import (
	"math"
	"testing"
)

func TestCfScalesWithInverseSqrtRe(t *testing.T) {
	cf := Cf(10, 1.5e-5, 1)
	rex := 10.0 / 1.5e-5
	want := 0.664 / math.Sqrt(rex)
	if math.Abs(cf-want) > 1e-9 {
		t.Errorf("Cf = %g, want %g", cf, want)
	}
}

func TestDoubleXReducesCf(t *testing.T) {
	cf1 := Cf(10, 1.5e-5, 1)
	cf2 := Cf(10, 1.5e-5, 2)
	if cf2 >= cf1 {
		t.Errorf("c_f should drop when x doubles: %g vs %g", cf2, cf1)
	}
	if math.Abs(cf2-cf1/math.Sqrt(2)) > 1e-9 {
		t.Errorf("c_f ratio wrong: %g vs %g", cf2, cf1/math.Sqrt(2))
	}
}

func TestDeltaScalesWithSqrtX(t *testing.T) {
	d1 := Delta(10, 1.5e-5, 1)
	d2 := Delta(10, 1.5e-5, 4)
	if math.Abs(d2-2*d1) > 1e-9 {
		t.Errorf("delta should double when x quadruples: %g vs %g", d2, 2*d1)
	}
}

func TestDoubleUThinsDelta(t *testing.T) {
	d1 := Delta(10, 1.5e-5, 1)
	d2 := Delta(20, 1.5e-5, 1)
	if d2 >= d1 {
		t.Errorf("delta should thin when U doubles: %g vs %g", d2, d1)
	}
}

func TestStationSummary(t *testing.T) {
	s := StationSummary(10, 1.5e-5, 1)
	if !s.IsValid() {
		t.Fatal("station summary invalid")
	}
	if math.Abs(s.Ratio-2.591867) > 1e-3 {
		t.Errorf("ratio = %g, want ~2.591867", s.Ratio)
	}
	cf, delta := CfDeltaPair(10, 1.5e-5, 1)
	if math.Abs(cf-s.Cf) > 1e-12 || math.Abs(delta-s.Delta) > 1e-12 {
		t.Error("pair mismatch with summary")
	}
}

func TestEngineeringInputs(t *testing.T) {
	air := AirLocalInput(10, 1)
	if air.Nu != NuAir {
		t.Error("air viscosity mismatch")
	}
	water := WaterLocalInput(1, 0.5)
	if water.Nu != NuWater {
		t.Error("water viscosity mismatch")
	}
	s := AirStationSummary(10, 1)
	if !s.IsValid() {
		t.Error("air station summary invalid")
	}
}

func TestCfAtRatioHelper(t *testing.T) {
	ref := Cf(10, 1.5e-5, 1)
	got := CfAtRatio(ref, 1, 4)
	if math.Abs(got-ref/2) > 1e-9 {
		t.Errorf("helper = %g, want %g", got, ref/2)
	}
}
