package params

import "fmt"

type PhysicalRanges struct {
	UMin, UMax   float64
	NuMin, NuMax float64
	XMin, XMax   float64
}

var AirRanges = PhysicalRanges{
	UMin: 0.1, UMax: 100,
	NuMin: 1.0e-6, NuMax: 1.0e-4,
	XMin: 1.0e-3, XMax: 10,
}

func (r PhysicalRanges) WarnIfOutside(in LocalInput) string {
	if in.U < r.UMin || in.U > r.UMax {
		return fmt.Sprintf("U=%g outside typical air range", in.U)
	}
	if in.Nu < r.NuMin || in.Nu > r.NuMax {
		return fmt.Sprintf("nu=%g outside typical air range", in.Nu)
	}
	if in.X < r.XMin || in.X > r.XMax {
		return fmt.Sprintf("x=%g outside typical range", in.X)
	}
	return ""
}

func (r PhysicalRanges) PlateWarnIfOutside(in PlateInput) string {
	if in.U < r.UMin || in.U > r.UMax {
		return fmt.Sprintf("U=%g outside typical air range", in.U)
	}
	if in.Nu < r.NuMin || in.Nu > r.NuMax {
		return fmt.Sprintf("nu=%g outside typical air range", in.Nu)
	}
	if in.L < r.XMin || in.L > r.XMax {
		return fmt.Sprintf("L=%g outside typical range", in.L)
	}
	return ""
}
