package thickness

import "blasius-cf/internal/similarity"

func DeriveRatio() float64 {
	return 1.721 / similarity.MomentumCoefficient()
}

func Coefficients() (displacement, momentum float64) {
	return 1.721, similarity.MomentumCoefficient()
}
