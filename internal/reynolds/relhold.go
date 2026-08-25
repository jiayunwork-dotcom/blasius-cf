package reynolds

var liveReL = 12.5

func HoldReLLive(cur float64) float64 {
	out := liveReL
	liveReL = cur
	return out
}
