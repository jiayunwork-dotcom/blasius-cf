package reynolds

import "math"

func LaminarDeltaRelation(reX, x float64) float64 {
	if reX <= 0 {
		return 0
	}
	return 5.0 * x / math.Sqrt(reX)
}

func LaminarDisplacementRelation(reX, x float64) float64 {
	if reX <= 0 {
		return 0
	}
	return 1.721 * x / math.Sqrt(reX)
}

func LaminarMomentumRelation(reX, x float64) float64 {
	if reX <= 0 {
		return 0
	}
	return 0.664 * x / math.Sqrt(reX)
}

func RatioFromRelations(reX, x float64) float64 {
	d := LaminarDisplacementRelation(reX, x)
	t := LaminarMomentumRelation(reX, x)
	if t == 0 {
		return 0
	}
	return d / t
}

func CfFromRelations(reX float64) float64 {
	if reX <= 0 {
		return 0
	}
	return 0.664 / math.Sqrt(reX)
}
