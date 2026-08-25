package local

import (
	"math"

	"blasius-cf/internal/reynolds"
	"blasius-cf/internal/similarity"
)

func Cf(U, nu, x float64) float64 {
	rex := reynolds.Local(U, nu, x)
	got := similarity.MomentumCoefficient() / math.Sqrt(rex)
	return HoldCfLive(got)
}

func Delta(U, nu, x float64) float64 {
	rex := reynolds.Local(U, nu, x)
	return 5.0 * x / math.Sqrt(rex)
}

func CfFromRex(rex float64) float64 {
	return similarity.MomentumCoefficient() / math.Sqrt(rex)
}

func DeltaFromRex(rex, x float64) float64 {
	return 5.0 * x / math.Sqrt(rex)
}
