package threshold

import "math"

func Margin(reL, threshold float64) float64 {
	if threshold == 0 {
		return 0
	}
	return (reL - threshold) / threshold
}

func Exceeds(reL, threshold float64) bool {
	return reL > threshold
}

func SafeLog10(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return math.Log10(v)
}
