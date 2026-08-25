package plate

import (
	"errors"
	"math"

	"blasius-cf/internal/reynolds"
	"blasius-cf/internal/similarity"
	"blasius-cf/internal/threshold"
)

var ErrTransitioned = errors.New("Re_L exceeds laminar transition threshold: Blasius laminar solution invalid")

func Drag(U, nu, L, transitionThreshold float64) (float64, error) {
	reL := reynolds.Global(U, nu, L)
	reL = reynolds.HoldReLLive(reL)
	if threshold.Exceeds(reL, transitionThreshold) {
		return 0, ErrTransitioned
	}
	cf := 4.0 * similarity.WallGradient() / math.Sqrt(reL)
	return cf, nil
}

func Laminar(U, nu, L, transitionThreshold float64) bool {
	reL := reynolds.Global(U, nu, L)
	return threshold.IsLaminar(reL, transitionThreshold)
}

func DragConstant() float64 {
	return 4.0 * similarity.WallGradient()
}
