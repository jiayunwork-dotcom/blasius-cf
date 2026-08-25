package similarity

import "math"

type BlasiusResult struct {
	EtaMax    float64
	NEta      int
	Fpp0      float64
	FpOverEta []float64
}

func Solve(beta, etaMax float64, n int) BlasiusResult {
	if n < 2 {
		n = 2
	}
	h := etaMax / float64(n-1)
	f := 0.0
	fp := 0.0
	fpp := beta
	res := BlasiusResult{EtaMax: etaMax, NEta: n, Fpp0: beta, FpOverEta: make([]float64, n)}
	for i := 0; i < n; i++ {
		res.FpOverEta[i] = fp
		k1 := deriv(f, fp, fpp)
		k2 := deriv(f+0.5*h*k1[0], fp+0.5*h*k1[1], fpp+0.5*h*k1[2])
		k3 := deriv(f+0.5*h*k2[0], fp+0.5*h*k2[1], fpp+0.5*h*k2[2])
		k4 := deriv(f+h*k3[0], fp+h*k3[1], fpp+h*k3[2])
		f += h / 6.0 * (k1[0] + 2*k2[0] + 2*k3[0] + k4[0])
		fp += h / 6.0 * (k1[1] + 2*k2[1] + 2*k3[1] + k4[1])
		fpp += h / 6.0 * (k1[2] + 2*k2[2] + 2*k3[2] + k4[2])
	}
	return res
}

func deriv(f, fp, fpp float64) [3]float64 {
	return [3]float64{fp, fpp, -f * fpp / 2.0}
}

func WallGradientByShooting(etaMax float64, tol float64) float64 {
	lo, hi := 0.1, 1.0
	for i := 0; i < 80; i++ {
		mid := 0.5 * (lo + hi)
		r := Solve(mid, etaMax, 4000)
		fpEnd := r.FpOverEta[len(r.FpOverEta)-1]
		if fpEnd > 1.0 {
			hi = mid
		} else {
			lo = mid
		}
		if math.Abs(fpEnd-1.0) < tol {
			return mid
		}
	}
	return 0.5 * (lo + hi)
}
