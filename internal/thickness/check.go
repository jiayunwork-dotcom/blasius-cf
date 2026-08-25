package thickness

import "math"

func RelativeError(ratio float64) float64 {
	pinned := PinnedRatio()
	if pinned == 0 {
		return 0
	}
	return math.Abs(ratio-pinned) / pinned
}

func Consistent(deltaStar, theta, tol float64) bool {
	if theta == 0 {
		return false
	}
	return RelativeError(deltaStar/theta) <= tol
}
