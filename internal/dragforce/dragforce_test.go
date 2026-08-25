package dragforce

import (
	"math"
	"testing"
)

func testInput() Input {
	return Input{U: 10, Nu: 1.5e-5, Rho: 1.225, L: 1.0, W: 0.5, Steps: 50}
}

func TestComputeBasic(t *testing.T) {
	in := testInput()
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.ReL <= 0 {
		t.Fatal("expected positive ReL")
	}
	if r.CF <= 0 {
		t.Fatal("expected positive CF")
	}
	if r.Force <= 0 {
		t.Fatal("expected positive force")
	}
	if len(r.WallShears) != 50 {
		t.Fatalf("expected 50 shears, got %d", len(r.WallShears))
	}
}

func TestComputeInvalidDensity(t *testing.T) {
	in := testInput()
	in.Rho = 0
	_, err := Compute(in)
	if err != ErrBadDensity {
		t.Fatalf("expected ErrBadDensity, got %v", err)
	}
}

func TestIntegrateDragMatchesFormula(t *testing.T) {
	in := testInput()
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	in.Steps = 1000
	integrated, err := IntegrateDrag(in)
	if err != nil {
		t.Fatal(err)
	}
	relErr := math.Abs(integrated-r.Force) / r.Force
	if relErr > 0.03 {
		t.Fatalf("integrated drag differs from formula: formula=%f integrated=%f relErr=%f", r.Force, integrated, relErr)
	}
}

func TestMaxShearAtLeadingEdge(t *testing.T) {
	in := testInput()
	ms, err := MaxShear(in)
	if err != nil {
		t.Fatal(err)
	}
	if ms.X > in.L/5 {
		t.Fatalf("max shear should be near leading edge, got x=%f", ms.X)
	}
}

func TestMeanShearPositive(t *testing.T) {
	in := testInput()
	mean, err := MeanShear(in)
	if err != nil {
		t.Fatal(err)
	}
	if mean <= 0 {
		t.Fatal("mean shear must be positive")
	}
}

func TestShearRatio(t *testing.T) {
	in := testInput()
	ratio, err := ShearRatio(in, 0.1, 0.4)
	if err != nil {
		t.Fatal(err)
	}
	expected := math.Sqrt(0.4 / 0.1)
	if math.Abs(ratio-expected) > 1e-9 {
		t.Fatalf("ratio wrong: got %f want %f", ratio, expected)
	}
}
