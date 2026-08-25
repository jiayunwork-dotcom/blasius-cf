package local

import "math"

func Millimetres(m float64) float64 { return m * 1000.0 }

func Metres(mm float64) float64 { return mm / 1000.0 }

func CfPercent(U, nu, x float64) float64 {
	return Cf(U, nu, x) * 100.0
}

func DeltaMillimetres(U, nu, x float64) float64 {
	return Millimetres(Delta(U, nu, x))
}

func DeltaStarMillimetres(U, nu, x float64) float64 {
	return Millimetres(DisplacedThickness(U, nu, x))
}

func DisplacedThickness(U, nu, x float64) float64 {
	rex := U * x / nu
	return 1.721 * x / math.Sqrt(rex)
}
