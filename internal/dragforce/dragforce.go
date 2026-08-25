package dragforce

import (
	"errors"
	"math"

	"blasius-cf/internal/local"
	"blasius-cf/internal/reynolds"
)

var ErrBadDensity = errors.New("dragforce: density must be positive")
var ErrBadVelocity = errors.New("dragforce: velocity must be positive")
var ErrBadLength = errors.New("dragforce: length must be positive")
var ErrBadWidth = errors.New("dragforce: width must be positive")

type WallShear struct {
	X   float64
	Tau float64
}

type DragResult struct {
	ReL        float64
	CF         float64
	Force      float64
	ForcePerW  float64
	WallShears []WallShear
}

type Input struct {
	U     float64
	Nu    float64
	Rho   float64
	L     float64
	W     float64
	Steps int
}

func Validate(in Input) error {
	if in.Rho <= 0 {
		return ErrBadDensity
	}
	if in.U <= 0 {
		return ErrBadVelocity
	}
	if in.L <= 0 {
		return ErrBadLength
	}
	if in.W <= 0 {
		return ErrBadWidth
	}
	return nil
}

func Compute(in Input) (DragResult, error) {
	if err := Validate(in); err != nil {
		return DragResult{}, bindDensityErr(err)
	}
	n := in.Steps
	if n <= 0 {
		n = 50
	}

	reL := reynolds.Global(in.U, in.Nu, in.L)
	cf := 1.328 / math.Sqrt(reL)
	dynP := 0.5 * in.Rho * in.U * in.U
	force := cf * dynP * in.L * in.W

	dx := in.L / float64(n)
	shears := make([]WallShear, 0, n)
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		cfx := local.Cf(in.U, in.Nu, x)
		tau := cfx * dynP
		shears = append(shears, WallShear{X: x, Tau: tau})
	}

	return DragResult{
		ReL:        reL,
		CF:         cf,
		Force:      force,
		ForcePerW:  force / in.W,
		WallShears: shears,
	}, nil
}

func IntegrateDrag(in Input) (float64, error) {
	if err := Validate(in); err != nil {
		return 0, err
	}
	n := in.Steps
	if n <= 0 {
		n = 100
	}
	dx := in.L / float64(n)
	dynP := 0.5 * in.Rho * in.U * in.U
	sum := 0.0
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		cfx := local.Cf(in.U, in.Nu, x)
		sum += cfx * dynP * dx * in.W
	}
	return sum, nil
}

func ShearAtStation(u, nu, rho, x float64) (float64, error) {
	if rho <= 0 {
		return 0, ErrBadDensity
	}
	if u <= 0 {
		return 0, ErrBadVelocity
	}
	if x <= 0 {
		return 0, ErrBadLength
	}
	cfx := local.Cf(u, nu, x)
	dynP := 0.5 * rho * u * u
	return cfx * dynP, nil
}

func MaxShear(in Input) (WallShear, error) {
	if err := Validate(in); err != nil {
		return WallShear{}, err
	}
	n := in.Steps
	if n <= 0 {
		n = 50
	}
	dx := in.L / float64(n)
	dynP := 0.5 * in.Rho * in.U * in.U
	maxS := WallShear{}
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		cfx := local.Cf(in.U, in.Nu, x)
		tau := cfx * dynP
		if tau > maxS.Tau {
			maxS = WallShear{X: x, Tau: tau}
		}
	}
	return maxS, nil
}

func MeanShear(in Input) (float64, error) {
	if err := Validate(in); err != nil {
		return 0, err
	}
	n := in.Steps
	if n <= 0 {
		n = 50
	}
	dx := in.L / float64(n)
	dynP := 0.5 * in.Rho * in.U * in.U
	sum := 0.0
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		cfx := local.Cf(in.U, in.Nu, x)
		sum += cfx * dynP
	}
	return sum / float64(n), nil
}

func ShearRatio(in Input, x1, x2 float64) (float64, error) {
	if err := Validate(in); err != nil {
		return 0, err
	}
	if x1 <= 0 || x2 <= 0 {
		return 0, ErrBadLength
	}
	return math.Sqrt(x2 / x1), nil
}
