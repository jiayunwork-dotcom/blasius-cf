package heattransfer

import (
	"math"
	"testing"
)

func testInput() Input {
	return Input{
		U:    10,
		Nu:   1.5e-5,
		L:    1.0,
		W:    0.5,
		Pr:   0.71,
		K:    0.026,
		Tw:   350,
		Tinf: 300,
	}
}

func TestComputeLocalBasic(t *testing.T) {
	in := testInput()
	r, err := ComputeLocal(in, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if r.NuX <= 0 {
		t.Fatal("expected positive NuX")
	}
	if r.HX <= 0 {
		t.Fatal("expected positive local heat transfer coefficient")
	}
}

func TestComputePlateBasic(t *testing.T) {
	in := testInput()
	r, err := ComputePlate(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Q <= 0 {
		t.Fatal("expected positive heat flux")
	}
	if r.HMean <= 0 {
		t.Fatal("expected positive mean h")
	}
}

func TestMeanNusseltTwiceLocal(t *testing.T) {
	reL := 1e5
	pr := 0.71
	nuLocal := LocalNusselt(reL, pr)
	nuMean := MeanNusselt(reL, pr)
	ratio := nuMean / nuLocal
	if math.Abs(ratio-2.0) > 0.01 {
		t.Fatalf("mean/local Nusselt ratio should be ~2: got %f", ratio)
	}
}

func TestThermalBoundaryThickness(t *testing.T) {
	delta := ThermalBoundaryThickness(0.5, 0.71, 1.5e-5, 10)
	if delta <= 0 {
		t.Fatal("expected positive thermal boundary thickness")
	}
	deltaVelocity := 5.0 * 0.5 / math.Sqrt(10*0.5/1.5e-5)
	if delta <= deltaVelocity {
		t.Fatal("for Pr < 1, thermal BL should be thicker than velocity BL")
	}
}

func TestHeatFluxDistribution(t *testing.T) {
	in := testInput()
	results, err := HeatFluxDistribution(in, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 10 {
		t.Fatalf("expected 10 results, got %d", len(results))
	}
	for i := 1; i < len(results); i++ {
		if results[i].HX >= results[i-1].HX {
			t.Fatal("local h should decrease with x (leading edge highest)")
		}
	}
}

func TestStantonNumber(t *testing.T) {
	st := StantonNumber(50, 1.225, 10, 1005)
	if st <= 0 || st > 0.1 {
		t.Fatalf("Stanton number out of range: %f", st)
	}
}

func TestReynoldsAnalogy(t *testing.T) {
	cfx := 0.005
	pr := 0.71
	st := ReynoldsAnalogy(cfx, pr)
	if st <= 0 {
		t.Fatal("expected positive Stanton from Reynolds analogy")
	}
	if st >= cfx {
		t.Fatal("Stanton should be less than cf/2 for Pr<1 effect")
	}
}

func TestValidateErrors(t *testing.T) {
	in := testInput()
	in.Pr = 0
	if err := Validate(in); err != ErrBadPrandtl {
		t.Fatal("expected ErrBadPrandtl")
	}
	in = testInput()
	in.K = -1
	if err := Validate(in); err != ErrBadThermalConductivity {
		t.Fatal("expected ErrBadThermalConductivity")
	}
	in = testInput()
	in.Tw = in.Tinf
	if err := Validate(in); err != ErrBadTemperature {
		t.Fatal("expected ErrBadTemperature")
	}
}
