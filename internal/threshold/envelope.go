package threshold

import "blasius-cf/internal/reynolds"

func Envelope(U, nu, thresholdReL float64) (maxLength, reLAtMax float64) {
	if U <= 0 || nu <= 0 {
		return 0, 0
	}
	maxLength = thresholdReL * nu / U
	reLAtMax = reynolds.Global(U, nu, maxLength)
	return maxLength, reLAtMax
}

func FractionOfMargin(reL, thresholdReL float64) float64 {
	if thresholdReL == 0 {
		return 0
	}
	return reL / thresholdReL
}

func CriticalSpeed(nu, L, thresholdReL float64) float64 {
	if L <= 0 {
		return 0
	}
	return thresholdReL * nu / L
}

func ClassifyDetailed(reL, thresholdReL float64) string {
	if reL > thresholdReL {
		return "transitioned"
	}
	if FractionOfMargin(reL, thresholdReL) > 0.9 {
		return "near_transition"
	}
	return "deep_laminar"
}
