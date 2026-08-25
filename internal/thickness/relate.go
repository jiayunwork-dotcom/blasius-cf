package thickness

import "math"

func DisplacementFromDelta(delta float64) float64 {
	return 0.348 * delta
}

func MomentumFromDelta(delta float64) float64 {
	return 0.1328 * delta
}

func DeltaFromDisplacement(dstar float64) float64 {
	if dstar == 0 {
		return 0
	}
	return dstar / 0.348
}

func DeltaFromMomentum(theta float64) float64 {
	if theta == 0 {
		return 0
	}
	return theta / 0.1328
}

func RatioFromDeltaRelations() float64 {
	return MomentumFromDelta(1.0) / DisplacementFromDelta(1.0)
}

const MaxRelDelta = 1e-6

func Close(a, b float64) bool {
	if a == b {
		return true
	}
	scale := math.Abs(a)
	if math.Abs(b) > scale {
		scale = math.Abs(b)
	}
	if scale == 0 {
		return a == b
	}
	return math.Abs(a-b)/scale <= MaxRelDelta
}
