package local

import "math"

func ThicknessAtRatio(ref float64, x1, x2 float64) float64 {
	if x1 <= 0 {
		return 0
	}
	return ref * math.Sqrt(x2/x1)
}

func CfAtRatio(ref float64, x1, x2 float64) float64 {
	if x1 <= 0 {
		return 0
	}
	return ref * math.Sqrt(x1/x2)
}
