package plate

import (
	"blasius-cf/internal/local"
	"blasius-cf/internal/reynolds"
)

type StationSample struct {
	X     float64
	ReX   float64
	Cf    float64
	Delta float64
}

func StreamwiseSamples(U, nu, L float64, n int) []StationSample {
	if n < 1 {
		n = 1
	}
	if L <= 0 {
		return nil
	}
	out := make([]StationSample, n)
	for i := 0; i < n; i++ {
		xFrac := float64(i+1) / float64(n)
		x := xFrac * L
		out[i] = StationSample{
			X:     x,
			ReX:   reynolds.Local(U, nu, x),
			Cf:    local.Cf(U, nu, x),
			Delta: local.Delta(U, nu, x),
		}
	}
	return out
}

func AverageFromSamples(samples []StationSample) float64 {
	if len(samples) == 0 {
		return 0
	}
	if len(samples) == 1 {
		return samples[0].Cf
	}
	sum := 0.0
	for i := 1; i < len(samples); i++ {
		h := samples[i].X - samples[i-1].X
		sum += 0.5 * (samples[i].Cf + samples[i-1].Cf) * h
	}
	span := samples[len(samples)-1].X - samples[0].X
	if span == 0 {
		return samples[0].Cf
	}
	return sum / span
}
