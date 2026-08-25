package format

import (
	"strings"
	"testing"

	"blasius-cf/internal/params"
)

func TestLocalTableContainsKeys(t *testing.T) {
	r := params.LocalResult{ReX: 6.6e5, Cf: 8e-4, Delta: 6e-3, DeltaStar: 2e-3, Theta: 8e-4, Ratio: 2.591}
	tbl := LocalTable(r)
	for _, key := range []string{"Re_x", "c_f", "delta", "delta*", "theta"} {
		if !strings.Contains(tbl, key) {
			t.Errorf("table missing %s: %s", key, tbl)
		}
	}
}

func TestPlateTableLaminar(t *testing.T) {
	r := params.PlateResult{ReL: 3.3e5, CF: 2.3e-3, Laminar: true, Threshold: 5e5}
	tbl := PlateTable(r)
	if !strings.Contains(tbl, "laminar    = yes") {
		t.Errorf("plate table wrong: %s", tbl)
	}
}

func TestHeader(t *testing.T) {
	h := Header("test")
	if !strings.HasPrefix(h, "------------") {
		t.Errorf("header malformed: %s", h)
	}
}

func TestFormatHelpers(t *testing.T) {
	if FormatRe(6.667e5) == "" {
		t.Error("FormatRe empty")
	}
	if FormatCoeff(8.134e-4) == "" {
		t.Error("FormatCoeff empty")
	}
	if FormatLength(6e-3) == "" {
		t.Error("FormatLength empty")
	}
	if FormatPercent(8.134e-4) == "" {
		t.Error("FormatPercent empty")
	}
	if FormatBool(true) != "yes" {
		t.Error("FormatBool true wrong")
	}
}
