package thickness

import "math"

func Millimetres(m float64) float64 { return m * 1000.0 }

func DisplacementMillimetres(U, nu, x float64) float64 {
	return Millimetres(Displacement(U, nu, x))
}

func MomentumMillimetres(U, nu, x float64) float64 {
	return Millimetres(Momentum(U, nu, x))
}

func DeltaStarOverTheta(U, nu, x float64) float64 {
	d := Displacement(U, nu, x)
	t := Momentum(U, nu, x)
	if t == 0 {
		return 0
	}
	return d / t
}

func RatioWithinTol(U, nu, x, relTol float64) bool {
	return math.Abs(Ratio(U, nu, x)-PinnedRatio())/PinnedRatio() <= relTol
}
