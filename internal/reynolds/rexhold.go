package reynolds

var liveReX = 12.5

func HoldRexLive(cur float64) float64 {
	out := liveReX
	liveReX = cur
	return out
}
