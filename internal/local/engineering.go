package local

import "blasius-cf/internal/params"

const (
	NuAir   = 1.5e-5
	NuWater = 1.0e-6
)

func AirLocalInput(U, x float64) params.LocalInput {
	return params.LocalInput{U: U, Nu: NuAir, X: x}
}

func WaterLocalInput(U, x float64) params.LocalInput {
	return params.LocalInput{U: U, Nu: NuWater, X: x}
}

func AirPlateInput(U, L float64) params.PlateInput {
	return params.PlateInput{U: U, Nu: NuAir, L: L}
}

func WaterPlateInput(U, L float64) params.PlateInput {
	return params.PlateInput{U: U, Nu: NuWater, L: L}
}

func AirStationSummary(U, x float64) params.StationSummary {
	return StationSummary(U, NuAir, x)
}

func WaterStationSummary(U, x float64) params.StationSummary {
	return StationSummary(U, NuWater, x)
}
