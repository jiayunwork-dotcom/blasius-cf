package momentum

import (
	"math"
	"testing"
)

func TestMomentumThicknessReynolds(t *testing.T) {
	re, err := MomentumThicknessReynolds(10, 1.5e-5, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if re <= 0 {
		t.Fatal("expected positive Re_theta")
	}
}

func TestIntegrate(t *testing.T) {
	results, err := Integrate(10, 1.5e-5, 1.0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 20 {
		t.Fatalf("expected 20, got %d", len(results))
	}
	for i := 1; i < len(results); i++ {
		if results[i].Theta < results[i-1].Theta {
			t.Fatal("theta should grow with x")
		}
	}
}

func TestShapeFactorBlasius(t *testing.T) {
	h := ShapeFactorBlasius()
	if math.Abs(h-2.5916) > 0.01 {
		t.Fatalf("unexpected shape factor: %f", h)
	}
}

func TestCheckTransitionFarDownstream(t *testing.T) {
	trans, reTheta, err := CheckTransition(10, 1.5e-5, 5.0)
	if err != nil {
		t.Fatal(err)
	}
	if !trans {
		t.Fatalf("at x=5m should transition: Re_theta=%f", reTheta)
	}
}

func TestCheckTransitionNearLeading(t *testing.T) {
	trans, _, err := CheckTransition(10, 1.5e-5, 0.001)
	if err != nil {
		t.Fatal(err)
	}
	if trans {
		t.Fatal("at x=1mm should NOT have transitioned")
	}
}

func TestVerifyThwaites(t *testing.T) {
	theta, err := VerifyThwaites(10, 1.5e-5, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if theta <= 0 {
		t.Fatal("Thwaites theta must be positive")
	}
}

func TestGrowthRate(t *testing.T) {
	g, err := GrowthRate(10, 1.5e-5, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if g <= 0 || g >= 1 {
		t.Fatalf("growth rate should be small positive: got %f", g)
	}
}
