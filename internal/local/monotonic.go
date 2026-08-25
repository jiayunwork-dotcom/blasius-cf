package local

import "math"

func CfMonotonic(U, nu, x1, x2 float64) bool {
	if x1 <= 0 || x2 <= 0 {
		return false
	}
	return Cf(U, nu, x2) <= Cf(U, nu, x1)
}

func DeltaMonotonic(U, nu, x1, x2 float64) bool {
	if x1 <= 0 || x2 <= 0 {
		return false
	}
	return Delta(U, nu, x2) >= Delta(U, nu, x1)
}

func CfVersusU(nu, x, U1, U2 float64) float64 {
	if U1 <= 0 || U2 <= 0 {
		return 0
	}
	return Cf(U2, nu, x) / Cf(U1, nu, x)
}

func DeltaVersusU(nu, x, U1, U2 float64) float64 {
	if U1 <= 0 || U2 <= 0 {
		return 0
	}
	return Delta(U2, nu, x) / Delta(U1, nu, x)
}

func CfVersusNu(U, x, nu1, nu2 float64) float64 {
	if nu1 <= 0 || nu2 <= 0 {
		return 0
	}
	return Cf(U, nu2, x) / Cf(U, nu1, x)
}

const RelTol = 1e-9

func ApproxEq(a, b float64) bool {
	if a == b {
		return true
	}
	d := math.Abs(a - b)
	scale := math.Abs(a)
	if scale < math.Abs(b) {
		scale = math.Abs(b)
	}
	if scale == 0 {
		return d == 0
	}
	return d/scale <= RelTol
}
