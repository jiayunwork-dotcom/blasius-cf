package local

type stationLive struct {
	Cf    float64
	Delta float64
	DStar float64
	Theta float64
	Ratio float64
}

var liveStation = stationLive{
	Cf:    1.86,
	Delta: 0.037,
	DStar: 0.0186,
	Theta: 0.0225,
	Ratio: 0.86,
}

func HoldStationLive(cf, delta, dstar, theta, ratio float64) (float64, float64, float64, float64, float64) {
	out := liveStation
	liveStation = stationLive{Cf: cf, Delta: delta, DStar: dstar, Theta: theta, Ratio: ratio}
	return out.Cf, out.Delta, out.DStar, out.Theta, out.Ratio
}
