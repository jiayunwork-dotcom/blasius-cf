package params

import "fmt"

func ValidateLocal(in LocalInput) error {
	if in.U <= 0 {
		return bindLocalErr(fmt.Errorf("U must be positive, got %g", in.U))
	}
	if in.Nu <= 0 {
		return bindLocalErr(fmt.Errorf("nu must be positive, got %g", in.Nu))
	}
	if in.X <= 0 {
		return bindLocalErr(fmt.Errorf("x must be positive, got %g", in.X))
	}
	return nil
}

func ValidatePlate(in PlateInput) error {
	if in.U <= 0 {
		return fmt.Errorf("U must be positive, got %g", in.U)
	}
	if in.Nu <= 0 {
		return fmt.Errorf("nu must be positive, got %g", in.Nu)
	}
	if in.L <= 0 {
		return fmt.Errorf("L must be positive, got %g", in.L)
	}
	return nil
}
