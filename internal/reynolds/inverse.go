package reynolds

import "math"

func StationFromReX(U, nu, reX float64) float64 {
	if U == 0 {
		return 0
	}
	return reX * nu / U
}

func LengthFromReL(U, nu, reL float64) float64 {
	if U == 0 {
		return 0
	}
	return reL * nu / U
}

func VelocityFromReX(nu, x, reX float64) float64 {
	if x == 0 {
		return 0
	}
	return reX * nu / x
}

func DoublingXIncreasesReByTwo(U, nu, x float64) float64 {
	return Local(U, nu, 2*x) / Local(U, nu, x)
}

func SqrtReGrowth(U, nu, x float64) float64 {
	return math.Sqrt(Local(U, nu, x))
}
