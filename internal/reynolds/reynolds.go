package reynolds

import "math"

func Local(U, nu, x float64) float64 {
	return U * x / nu
}

func Global(U, nu, L float64) float64 {
	return U * L / nu
}

func Scale(U, nu float64) float64 {
	return math.Sqrt(U / nu)
}

func Growth(U, nu, x float64) float64 {
	return math.Sqrt(Local(U, nu, x))
}
