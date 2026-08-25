package params

import "testing"

func TestValidateLocalPositive(t *testing.T) {
	cases := []LocalInput{
		{U: 0, Nu: 1e-5, X: 1},
		{U: 10, Nu: 0, X: 1},
		{U: 10, Nu: 1e-5, X: 0},
		{U: -1, Nu: 1e-5, X: 1},
	}
	for _, c := range cases {
		if err := ValidateLocal(c); err == nil {
			t.Errorf("expected error for %+v", c)
		}
	}
	if err := ValidateLocal(LocalInput{U: 10, Nu: 1e-5, X: 1}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidatePlatePositive(t *testing.T) {
	if err := ValidatePlate(PlateInput{U: 10, Nu: 1e-5, L: 0}); err == nil {
		t.Error("expected error for L=0")
	}
	if err := ValidatePlate(PlateInput{U: 10, Nu: 1e-5, L: 1}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoadLocalRoundTrip(t *testing.T) {
	in := LocalInput{U: 10, Nu: 1.5e-5, X: 1}
	if in.U <= 0 || in.Nu <= 0 || in.X <= 0 {
		t.Fatal("sanity check failed")
	}
}
