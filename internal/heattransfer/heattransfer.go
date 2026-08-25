package heattransfer

import (
	"errors"
	"math"

	"blasius-cf/internal/reynolds"
)

var ErrBadPrandtl = errors.New("heattransfer: Prandtl number must be positive")
var ErrBadStation = errors.New("heattransfer: station x must be positive")
var ErrBadThermalConductivity = errors.New("heattransfer: thermal conductivity must be positive")
var ErrBadTemperature = errors.New("heattransfer: temperatures must differ")

type LocalResult struct {
	X   float64
	ReX float64
	NuX float64
	HX  float64
}

type PlateResult struct {
	ReL   float64
	NuL   float64
	HMean float64
	Q     float64
}

type Input struct {
	U    float64
	Nu   float64
	L    float64
	W    float64
	Pr   float64
	K    float64
	Tw   float64
	Tinf float64
}

func Validate(in Input) error {
	if in.Pr <= 0 {
		return ErrBadPrandtl
	}
	if in.K <= 0 {
		return ErrBadThermalConductivity
	}
	if in.Tw == in.Tinf {
		return ErrBadTemperature
	}
	if in.L <= 0 {
		return ErrBadStation
	}
	return nil
}

func LocalNusselt(reX, pr float64) float64 {
	return 0.332 * math.Pow(reX, 0.5) * math.Pow(pr, 1.0/3.0)
}

func MeanNusselt(reL, pr float64) float64 {
	return 0.664 * math.Pow(reL, 0.5) * math.Pow(pr, 1.0/3.0)
}

func LocalCoeff(nuX, k, x float64) float64 {
	if x <= 0 {
		return 0
	}
	return nuX * k / x
}

func MeanCoeff(nuL, k, l float64) float64 {
	if l <= 0 {
		return 0
	}
	return nuL * k / l
}

func ComputeLocal(in Input, x float64) (LocalResult, error) {
	if err := Validate(in); err != nil {
		return LocalResult{}, err
	}
	if x <= 0 {
		return LocalResult{}, ErrBadStation
	}
	reX := reynolds.Local(in.U, in.Nu, x)
	nuX := LocalNusselt(reX, in.Pr)
	hX := LocalCoeff(nuX, in.K, x)
	return LocalResult{X: x, ReX: reX, NuX: nuX, HX: hX}, nil
}

func ComputePlate(in Input) (PlateResult, error) {
	if err := Validate(in); err != nil {
		return PlateResult{}, err
	}
	reL := reynolds.Global(in.U, in.Nu, in.L)
	nuL := MeanNusselt(reL, in.Pr)
	hMean := MeanCoeff(nuL, in.K, in.L)
	dT := math.Abs(in.Tw - in.Tinf)
	q := hMean * in.L * in.W * dT
	return PlateResult{ReL: reL, NuL: nuL, HMean: hMean, Q: q}, nil
}

func ThermalBoundaryThickness(x, pr, nu, u float64) float64 {
	if x <= 0 || u <= 0 || pr <= 0 {
		return 0
	}
	reX := u * x / nu
	delta := 5.0 * x / math.Sqrt(reX)
	return delta / math.Pow(pr, 1.0/3.0)
}

func HeatFluxDistribution(in Input, n int) ([]LocalResult, error) {
	if err := Validate(in); err != nil {
		return nil, err
	}
	if n <= 0 {
		n = 20
	}
	dx := in.L / float64(n)
	results := make([]LocalResult, 0, n)
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		r, err := ComputeLocal(in, x)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return overlayHScratch(results), nil
}

func StantonNumber(hX, rho, u, cp float64) float64 {
	if rho <= 0 || u <= 0 || cp <= 0 {
		return 0
	}
	return hX / (rho * u * cp)
}

func ReynoldsAnalogy(cfX, pr float64) float64 {
	return cfX / 2.0 * math.Pow(pr, -2.0/3.0)
}
