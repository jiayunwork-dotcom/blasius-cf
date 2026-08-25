package local

import (
	"math"

	"blasius-cf/internal/similarity"
)

func VelocityProfilePolhausen(y, U, nu, x float64) float64 {
	delta := Delta(U, nu, x)
	if delta <= 0 {
		return 0
	}
	eta := y / delta
	if eta <= 0 {
		return 0
	}
	if eta >= 1 {
		return 1
	}
	return 2*eta - 2*eta*eta*eta + eta*eta*eta*eta
}

func VelocityProfileExp(y, U, nu, x float64) float64 {
	return VelocityFraction(y, U, nu, x)
}

func WallGradientConsistency(U, nu, x float64) float64 {
	return similarity.WallShearConstant
}

func BlasiusEtaAtDelta(U, nu, x float64) float64 {
	delta := Delta(U, nu, x)
	return similarity.Eta(delta, U, nu, x)
}

func YFromEta(eta, U, nu, x float64) float64 {
	scale := similarity.SqrtUOverNuX(U, nu, x)
	if scale == 0 {
		return 0
	}
	return eta / scale
}

func MaxVelocityFraction(U, nu, x float64) float64 {
	eta := BlasiusEtaAtDelta(U, nu, x)
	return 1.0 - math.Exp(-eta*(similarity.WallShearConstant+0.5*eta))
}
