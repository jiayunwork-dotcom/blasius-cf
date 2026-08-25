package similarity

const LocalCfCoefficient = 2.0 * WallShearConstant

const PlateCfCoefficient = 4.0 * WallShearConstant

const MomentumThicknessCoefficient = 2.0 * WallShearConstant

const DisplacementThicknessCoefficient = 1.721

const BoundaryLayerCoefficient = 5.0

func RatioFromCoefficients() float64 {
	return DisplacementThicknessCoefficient / MomentumThicknessCoefficient
}
