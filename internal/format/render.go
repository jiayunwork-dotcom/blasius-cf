package format

import (
	"strings"

	"blasius-cf/internal/params"
)

func LocalLines(r params.LocalResult) []string {
	return []string{
		"Re_x = " + Sci(r.ReX),
		"c_f  = " + Sci(r.Cf),
		"delta = " + Sci(r.Delta),
		"delta* = " + Sci(r.DeltaStar),
		"theta = " + Sci(r.Theta),
		"delta*/theta = " + Sci(r.Ratio),
	}
}

func PlateLines(r params.PlateResult) []string {
	lam := "no"
	if r.Laminar {
		lam = "yes"
	}
	return []string{
		"Re_L = " + Sci(r.ReL),
		"C_F = " + Sci(r.CF),
		"laminar = " + lam,
		"transition_threshold = " + Sci(r.Threshold),
	}
}

func Join(lines []string) string {
	return strings.Join(lines, "\n")
}
