package plate

import (
	"math"
	"testing"
)

func TestIntegralCFMatchesDrag(t *testing.T) {
	err := IntegralError(10, 1.5e-5, 0.5, DefaultReLForTest, 4000)
	if err > 2e-2 {
		t.Errorf("integral vs closed-form mismatch too large: %g", err)
	}
}

func TestStreamwiseSamplesAverage(t *testing.T) {
	samples := StreamwiseSamples(10, 1.5e-5, 0.5, 400)
	if len(samples) != 400 {
		t.Fatalf("want 400 samples, got %d", len(samples))
	}
	avg := AverageFromSamples(samples)
	cf, _ := Drag(10, 1.5e-5, 0.5, DefaultReLForTest)
	if math.Abs(avg-cf)/cf > 5e-2 {
		t.Errorf("sample average %g vs C_F %g", avg, cf)
	}
}

func TestStreamwiseCFDecays(t *testing.T) {
	samples := StreamwiseSamples(10, 1.5e-5, 0.5, 10)
	if samples[0].Cf <= samples[len(samples)-1].Cf {
		t.Error("local c_f should decay along the plate")
	}
}
