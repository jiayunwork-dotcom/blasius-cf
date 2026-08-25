package reynolds

import (
	"math"
	"testing"
)

func TestStationFromReX(t *testing.T) {
	x := StationFromReX(10, 1.5e-5, 6.6667e5)
	if math.Abs(x-1.0) > 1e-3 {
		t.Errorf("x = %g, want 1", x)
	}
}

func TestLengthFromReL(t *testing.T) {
	L := LengthFromReL(10, 1.5e-5, 3.3333e5)
	if math.Abs(L-0.5) > 1e-3 {
		t.Errorf("L = %g, want 0.5", L)
	}
}

func TestCompareStationsLinear(t *testing.T) {
	r := CompareStations(10, 1.5e-5, 1, 3)
	if math.Abs(r-3.0) > 1e-9 {
		t.Errorf("ratio = %g, want 3", r)
	}
}

func TestIsCritical(t *testing.T) {
	if !IsCritical(5.0e5, 5.0e5) {
		t.Error("should be critical at threshold")
	}
}
