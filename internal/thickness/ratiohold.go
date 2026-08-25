package thickness

var liveRatio = 0.86

func HoldRatioLive(cur float64) float64 {
	out := liveRatio
	liveRatio = cur
	return out
}
