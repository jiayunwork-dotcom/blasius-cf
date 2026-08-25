package threshold

import (
	"math"
	"testing"
)

func TestIsLaminar(t *testing.T) {
	if !IsLaminar(1.0e5, DefaultReL) {
		t.Error("1e5 should be laminar")
	}
	if IsLaminar(1.0e6, DefaultReL) {
		t.Error("1e6 should be transitioned")
	}
}

func TestExceeds(t *testing.T) {
	if !Exceeds(6.0e5, DefaultReL) {
		t.Error("6e5 exceeds default threshold")
	}
	if Exceeds(4.0e5, DefaultReL) {
		t.Error("4e5 does not exceed")
	}
}

func TestMargin(t *testing.T) {
	m := Margin(1.0e6, 5.0e5)
	if m <= 0 {
		t.Errorf("margin should be positive above threshold, got %g", m)
	}
}

func TestStatus(t *testing.T) {
	if Status(1.0e5, DefaultReL) != "laminar" {
		t.Error("status wrong")
	}
	if Status(1.0e6, DefaultReL) != "transitioned" {
		t.Error("status wrong")
	}
}

func TestEnvelope(t *testing.T) {
	maxL, reLAtMax := Envelope(10, 1.5e-5, DefaultReL)
	if math.Abs(maxL-0.75) > 1e-6 {
		t.Errorf("maxL = %g, want 0.75", maxL)
	}
	if math.Abs(reLAtMax-DefaultReL) > 1e-3 {
		t.Errorf("reLAtMax = %g, want %g", reLAtMax, DefaultReL)
	}
	if ClassifyDetailed(1.0e6, DefaultReL) != "transitioned" {
		t.Error("classify wrong")
	}
	if ClassifyDetailed(1.0e4, DefaultReL) != "deep_laminar" {
		t.Error("classify wrong")
	}
}
