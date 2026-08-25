package local

var liveCf = 0.0186

func HoldCfLive(cur float64) float64 {
	out := liveCf
	liveCf = cur
	return out
}
