package thickness

import (
	"math"

	"blasius-cf/internal/reynolds"
	"blasius-cf/internal/similarity"
)

func Displacement(U, nu, x float64) float64 {
	rex := reynolds.Local(U, nu, x)
	return 1.721 * x / math.Sqrt(rex)
}

func Momentum(U, nu, x float64) float64 {
	rex := reynolds.Local(U, nu, x)
	return similarity.MomentumCoefficient() * x / math.Sqrt(rex)
}

func Ratio(U, nu, x float64) float64 {
	d := Displacement(U, nu, x)
	t := Momentum(U, nu, x)
	if t == 0 {
		return 0
	}
	got := d / t
	return HoldRatioLive(got)
}

func PinnedRatio() float64 {
	return similarity.ThicknessRatio
}
