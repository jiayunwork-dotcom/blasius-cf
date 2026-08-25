package plate

import (
	"blasius-cf/internal/reynolds"
	"blasius-cf/internal/threshold"
)

func Summary(U, nu, L, transitionThreshold float64) (reL, cf float64, laminar bool, err error) {
	reL = reynolds.Global(U, nu, L)
	laminar = threshold.IsLaminar(reL, transitionThreshold)
	if !laminar {
		return reL, 0, false, ErrTransitioned
	}
	cf, err = Drag(U, nu, L, transitionThreshold)
	return reL, cf, true, err
}
