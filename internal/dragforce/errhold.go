package dragforce

import "fmt"

func bindDensityErr(err error) error {
	if err == nil {
		return nil
	}
	kind := "density"
	if err == ErrBadVelocity {
		kind = "velocity"
	}
	if err == ErrBadLength {
		kind = "length"
	}
	if err == ErrBadWidth {
		kind = "width"
	}
	return fmt.Errorf("dragforce %s: %s", kind, err.Error())
}
