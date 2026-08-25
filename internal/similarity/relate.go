package similarity

import "math"

func LocalCfCoefficientFromConstant() float64 {
	return 2.0 * WallShearConstant
}

func PlateCfCoefficientFromConstant() float64 {
	return 4.0 * WallShearConstant
}

func DisplacementCoefficientFromConstant() float64 {
	return DisplacementThicknessCoefficient
}

func BoundaryLayerCoefficientFromConstant() float64 {
	return BoundaryLayerCoefficient
}

func EtaOfPoint(y, U, nu, x float64) float64 {
	return Eta(y, U, nu, x)
}

func ReynoldsOfEtaGrowth(U, nu, x float64) float64 {
	s := SqrtUOverNuX(U, nu, x)
	return x * s
}

func WallGradientError(estimate float64) float64 {
	return math.Abs(estimate - WallShearConstant)
}
