package local

import (
	"math"

	"blasius-cf/internal/similarity"
)

func VelocityFraction(y, U, nu, x float64) float64 {
	eta := similarity.Eta(y, U, nu, x)
	a := similarity.WallShearConstant
	b := 0.5
	return 1.0 - math.Exp(-eta*(a+b*eta))
}

func WallShear(rho, U, nu, x float64) float64 {
	return rho * nu * U * similarity.WallShearConstant * similarity.SqrtUOverNuX(U, nu, x)
}

func FrictionVelocity(rho, U, nu, x float64) float64 {
	tau := WallShear(rho, U, nu, x)
	if rho <= 0 {
		return 0
	}
	return math.Sqrt(tau / rho)
}
