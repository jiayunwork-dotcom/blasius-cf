package plate

import (
	"math"
	"testing"
)

func TestDragLaminar(t *testing.T) {
	cf, err := Drag(10, 1.5e-5, 0.5, DefaultReLForTest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	reL := 10.0 * 0.5 / 1.5e-5
	want := 1.328 / math.Sqrt(reL)
	if math.Abs(cf-want) > 1e-9 {
		t.Errorf("C_F = %g, want %g", cf, want)
	}
}

func TestDragTransitionedRejected(t *testing.T) {
	_, err := Drag(10, 1.5e-5, 1.0, DefaultReLForTest)
	if err == nil {
		t.Fatal("expected transition error")
	}
}

func TestDragConstant(t *testing.T) {
	if math.Abs(DragConstant()-1.328) > 1e-9 {
		t.Errorf("DragConstant = %g, want 1.328", DragConstant())
	}
}

func TestSummaryLaminarFlag(t *testing.T) {
	_, _, lam, err := Summary(10, 1.5e-5, 0.5, DefaultReLForTest)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !lam {
		t.Error("should report laminar")
	}
}

const DefaultReLForTest = 5.0e5

func TestMaxLaminarLength(t *testing.T) {
	maxL := MaxLaminarLength(10, 1.5e-5, DefaultReLForTest)
	if math.Abs(maxL-0.75) > 1e-6 {
		t.Errorf("maxL = %g, want 0.75", maxL)
	}
	_, _, lam := DesignReport(10, 1.5e-5, 0.5, DefaultReLForTest)
	if !lam {
		t.Error("0.5 m should be laminar")
	}
}
