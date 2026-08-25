package params

import "testing"

func TestWarnIfOutsideAir(t *testing.T) {
	in := LocalInput{U: 10, Nu: 1.5e-5, X: 1}
	if msg := AirRanges.WarnIfOutside(in); msg != "" {
		t.Errorf("unexpected warning: %s", msg)
	}
	bad := LocalInput{U: 1e6, Nu: 1.5e-5, X: 1}
	if msg := AirRanges.WarnIfOutside(bad); msg == "" {
		t.Error("expected warning for huge U")
	}
}

func TestPlateWarnIfOutside(t *testing.T) {
	in := PlateInput{U: 10, Nu: 1.5e-5, L: 0.5}
	if msg := AirRanges.PlateWarnIfOutside(in); msg != "" {
		t.Errorf("unexpected warning: %s", msg)
	}
}

func TestBuildStationSummary(t *testing.T) {
	in := LocalInput{U: 10, Nu: 1.5e-5, X: 1}
	s := BuildStationSummary(in, 6.6e5, 8e-4, 6e-3, 2e-3, 8e-4, 2.591)
	if !s.IsValid() {
		t.Error("station summary should be valid")
	}
	if s.Cf != 8e-4 {
		t.Error("cf not stored")
	}
}

func TestBuildPlateSummary(t *testing.T) {
	in := PlateInput{U: 10, Nu: 1.5e-5, L: 0.5}
	p := BuildPlateSummary(in, 3.3e5, 2.3e-3, true, 5e5)
	if !p.IsValid() {
		t.Error("plate summary should be valid")
	}
}

func TestConvertHelpers(t *testing.T) {
	r := ToLocalResult(10, 1.5e-5, 1, 6.6e5, 8e-4, 6e-3, 2e-3, 8e-4, 2.591)
	if r.Cf != 8e-4 {
		t.Error("convert local mismatch")
	}
	p := ToPlateResult(10, 1.5e-5, 0.5, 3.3e5, 2.3e-3, true, 5e5)
	if !p.Laminar || p.CF != 2.3e-3 {
		t.Error("convert plate mismatch")
	}
}
