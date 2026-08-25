package similarity

const WallShearConstant = 0.332

const MomentumConstant = 0.664

const ThicknessRatio = 2.591867

func Eta(y, U, nu, x float64) float64 {
	return y * SqrtUOverNuX(U, nu, x)
}

func SqrtUOverNuX(U, nu, x float64) float64 {
	return sqrt(U / (nu * x))
}
