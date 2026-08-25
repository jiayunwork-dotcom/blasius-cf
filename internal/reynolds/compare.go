package reynolds

import "math"

func CompareStations(U, nu, x1, x2 float64) float64 {
	if x1 == 0 {
		return 0
	}
	return Local(U, nu, x2) / Local(U, nu, x1)
}

func CompareVelocities(nu, x, U1, U2 float64) float64 {
	if U1 == 0 {
		return 0
	}
	return Local(U2, nu, x) / Local(U1, nu, x)
}

func CompareViscosities(U, x, nu1, nu2 float64) float64 {
	if nu2 == 0 {
		return 0
	}
	return Local(U, nu2, x) / Local(U, nu1, x)
}

func IsCritical(reL, threshold float64) bool {
	if threshold == 0 {
		return false
	}
	rel := math.Abs(reL-threshold) / threshold
	return rel <= 0.01
}
