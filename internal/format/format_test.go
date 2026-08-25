package format

import (
	"strconv"
	"strings"
	"testing"
)

func TestSci(t *testing.T) {
	got := Sci(8.134e-4)
	if got == "" {
		t.Errorf("Sci returned empty")
	}
	if _, err := strconv.ParseFloat(got, 64); err != nil {
		t.Errorf("Sci not a parseable float: %s", got)
	}
}

func TestRow(t *testing.T) {
	r := Row("c_f", 8.134e-4)
	if !strings.HasPrefix(r, "c_f = ") {
		t.Errorf("Row malformed: %s", r)
	}
}

func TestLocalLinesCount(t *testing.T) {
	lines := LocalLines(localResultForTest())
	if len(lines) != 6 {
		t.Errorf("expected 6 lines, got %d", len(lines))
	}
}

func TestPlateLinesLaminar(t *testing.T) {
	lines := PlateLines(plateResultForTest())
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "laminar = yes") {
		t.Errorf("expected laminar yes: %s", joined)
	}
}
