package plate

import (
	"math"

	"blasius-cf/internal/reynolds"
)

func CfFromRelations(reL float64) float64 {
	if reL <= 0 {
		return 0
	}
	return 1.328 / math.Sqrt(reL)
}

func DragFromReL(reL, threshold float64) (float64, error) {
	if reL > threshold {
		return 0, ErrTransitioned
	}
	return CfFromRelations(reL), nil
}

func ReLFromRelations(U, nu, L float64) float64 {
	return reynolds.Global(U, nu, L)
}

func ThinningWithSpeed(nu, L, U1, U2 float64) float64 {
	if U1 <= 0 || U2 <= 0 {
		return 0
	}
	return CfFromRelations(reynolds.Global(U2, nu, L)) /
		CfFromRelations(reynolds.Global(U1, nu, L))
}

func PlateCfVersusLength(U, nu, L1, L2 float64) float64 {
	if L1 <= 0 || L2 <= 0 {
		return 0
	}
	return CfFromRelations(reynolds.Global(U, nu, L2)) /
		CfFromRelations(reynolds.Global(U, nu, L1))
}

const SqrtHalf = 1.0 / math.Sqrt2
