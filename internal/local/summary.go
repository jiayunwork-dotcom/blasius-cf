package local

import (
	"blasius-cf/internal/params"
	"blasius-cf/internal/thickness"
)

func StationSummary(U, nu, x float64) params.StationSummary {
	reX := U * x / nu
	cf := Cf(U, nu, x)
	delta := Delta(U, nu, x)
	dstar := thickness.Displacement(U, nu, x)
	theta := thickness.Momentum(U, nu, x)
	ratio := thickness.Ratio(U, nu, x)
	return params.BuildStationSummary(
		params.LocalInput{U: U, Nu: nu, X: x},
		reX, cf, delta, dstar, theta, ratio,
	)
}

func CfDeltaPair(U, nu, x float64) (cf, delta float64) {
	return Cf(U, nu, x), Delta(U, nu, x)
}

func ThicknessPair(U, nu, x float64) (dstar, theta float64) {
	return thickness.Displacement(U, nu, x), thickness.Momentum(U, nu, x)
}
