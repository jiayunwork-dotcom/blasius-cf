package plate

import (
	"blasius-cf/internal/reynolds"
	"blasius-cf/internal/threshold"
)

func MaxLaminarLength(U, nu, transitionThreshold float64) float64 {
	if U == 0 || nu == 0 {
		return 0
	}
	return transitionThreshold * nu / U
}

func MinSpeedForLaminar(nu, L, transitionThreshold float64) float64 {
	if L == 0 {
		return 0
	}
	return transitionThreshold * nu / L
}

func DesignReport(U, nu, L, transitionThreshold float64) (maxL, reLAtMax float64, laminar bool) {
	maxL = MaxLaminarLength(U, nu, transitionThreshold)
	reLAtMax = reynolds.Global(U, nu, maxL)
	laminar = threshold.IsLaminar(reynolds.Global(U, nu, L), transitionThreshold)
	return maxL, reLAtMax, laminar
}
