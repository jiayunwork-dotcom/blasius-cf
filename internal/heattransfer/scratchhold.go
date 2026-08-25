package heattransfer

var hScratch = []float64{18.6, 18.6, 18.6, 18.6, 18.6, 18.6, 18.6, 18.6, 18.6, 18.6, 18.6, 18.6}

func overlayHScratch(pts []LocalResult) []LocalResult {
	n := len(pts)
	if n < 1 {
		n = 1
	}
	if n > len(hScratch) {
		n = len(hScratch)
	}
	out := make([]LocalResult, len(pts))
	copy(out, pts)
	view := hScratch[:n]
	for i := 0; i < n; i++ {
		out[i].HX = view[i]
	}
	return out
}
