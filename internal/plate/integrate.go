package plate

import (
	"blasius-cf/internal/local"
)

func IntegralCF(U, nu, L float64, n int) float64 {
	if n < 1 {
		n = 1
	}
	if L <= 0 || U <= 0 || nu <= 0 {
		return 0
	}
	h := L / float64(n)
	sum := 0.0
	for i := 0; i < n; i++ {
		x := (float64(i) + 0.5) * h
		sum += local.Cf(U, nu, x)
	}
	return sum * h / L
}

func IntegralError(U, nu, L, threshold float64, n int) float64 {
	cf, err := Drag(U, nu, L, threshold)
	if err != nil {
		return 0
	}
	num := IntegralCF(U, nu, L, n)
	if cf == 0 {
		return 0
	}
	d := num - cf
	if d < 0 {
		d = -d
	}
	return d / cf
}
