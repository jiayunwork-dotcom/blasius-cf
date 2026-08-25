package format

import (
	"strings"

	"blasius-cf/internal/params"
)

func LocalTable(r params.LocalResult) string {
	lines := []string{
		"Re_x       = " + Sci(r.ReX),
		"c_f        = " + Sci(r.Cf),
		"delta      = " + Sci(r.Delta),
		"delta*     = " + Sci(r.DeltaStar),
		"theta      = " + Sci(r.Theta),
		"delta*/th  = " + Sci(r.Ratio),
	}
	return strings.Join(lines, "\n")
}

func PlateTable(r params.PlateResult) string {
	lam := "no"
	if r.Laminar {
		lam = "yes"
	}
	lines := []string{
		"Re_L       = " + Sci(r.ReL),
		"C_F        = " + Sci(r.CF),
		"laminar    = " + lam,
		"threshold  = " + Sci(r.Threshold),
	}
	return strings.Join(lines, "\n")
}

func Header(title string) string {
	return strings.Repeat("-", 12) + " " + title + " " + strings.Repeat("-", 12)
}
