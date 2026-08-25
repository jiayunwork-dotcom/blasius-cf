package format

import "blasius-cf/internal/params"

func localResultForTest() params.LocalResult {
	return params.LocalResult{
		ReX:       6.667e5,
		Cf:        8.134e-4,
		Delta:     6.124e-3,
		DeltaStar: 2.107e-3,
		Theta:     8.134e-4,
		Ratio:     2.591,
	}
}

func plateResultForTest() params.PlateResult {
	return params.PlateResult{ReL: 3.33e5, CF: 2.3e-3, Laminar: true}
}
