package params

func ToLocalResult(U, nu, x, reX, cf, delta, dstar, theta, ratio float64) LocalResult {
	return LocalResult{
		U:         U,
		Nu:        nu,
		X:         x,
		ReX:       reX,
		Cf:        cf,
		Delta:     delta,
		DeltaStar: dstar,
		Theta:     theta,
		Ratio:     ratio,
	}
}

func ToPlateResult(U, nu, L, reL, cf float64, laminar bool, threshold float64) PlateResult {
	return PlateResult{
		U:         U,
		Nu:        nu,
		L:         L,
		ReL:       reL,
		CF:        cf,
		Laminar:   laminar,
		Threshold: threshold,
	}
}

func CloneLocal(in LocalInput) LocalInput {
	return LocalInput{U: in.U, Nu: in.Nu, X: in.X}
}

func ClonePlate(in PlateInput) PlateInput {
	return PlateInput{U: in.U, Nu: in.Nu, L: in.L}
}
