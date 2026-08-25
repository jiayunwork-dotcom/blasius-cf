package params

type StationSummary struct {
	Input     LocalInput
	ReX       float64
	Cf        float64
	Delta     float64
	DeltaStar float64
	Theta     float64
	Ratio     float64
}

func BuildStationSummary(in LocalInput, reX, cf, delta, dstar, theta, ratio float64) StationSummary {
	return StationSummary{
		Input:     in,
		ReX:       reX,
		Cf:        cf,
		Delta:     delta,
		DeltaStar: dstar,
		Theta:     theta,
		Ratio:     ratio,
	}
}

type PlateSummary struct {
	Input     PlateInput
	ReL       float64
	CF        float64
	Laminar   bool
	Threshold float64
}

func BuildPlateSummary(in PlateInput, reL, cf float64, laminar bool, threshold float64) PlateSummary {
	return PlateSummary{
		Input:     in,
		ReL:       reL,
		CF:        cf,
		Laminar:   laminar,
		Threshold: threshold,
	}
}

func (s StationSummary) IsValid() bool {
	return s.Input.U > 0 && s.Input.Nu > 0 && s.Input.X > 0 && s.ReX > 0
}

func (p PlateSummary) IsValid() bool {
	return p.Laminar && p.ReL > 0 && p.CF > 0
}
