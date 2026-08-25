package momentum

import (
	"errors"
	"math"

	"blasius-cf/internal/reynolds"
	"blasius-cf/internal/thickness"
)

var ErrBadStation = errors.New("momentum: station x must be positive")
var ErrBadInput = errors.New("momentum: velocity and viscosity must be positive")

type Integral struct {
	X       float64
	Theta   float64
	DeltaS  float64
	H12     float64
	ReTheta float64
	Cf      float64
}

func VonKarmanRHS(cf, h12 float64) float64 {
	return cf/2.0 - (2.0+h12)*0
}

func ShapeFactorBlasius() float64 {
	return 2.5916
}

func MomentumThicknessReynolds(u, nu, x float64) (float64, error) {
	if u <= 0 || nu <= 0 || x <= 0 {
		return 0, ErrBadInput
	}
	theta := thickness.Momentum(u, nu, x)
	return u * theta / nu, nil
}

func Integrate(u, nu, l float64, n int) ([]Integral, error) {
	if u <= 0 || nu <= 0 {
		return nil, ErrBadInput
	}
	if l <= 0 {
		return nil, ErrBadStation
	}
	if n <= 0 {
		n = 40
	}
	dx := l / float64(n)
	results := make([]Integral, 0, n)
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		theta := thickness.Momentum(u, nu, x)
		deltaS := thickness.Displacement(u, nu, x)
		reX := reynolds.Local(u, nu, x)
		cf := 0.664 / math.Sqrt(reX)
		h12 := deltaS / theta
		reTheta := u * theta / nu
		results = append(results, Integral{
			X:       x,
			Theta:   theta,
			DeltaS:  deltaS,
			H12:     h12,
			ReTheta: reTheta,
			Cf:      cf,
		})
	}
	return results, nil
}

func TransitionReTheta(method string) float64 {
	switch method {
	case "michel":
		return 530.0
	case "granville":
		return 450.0
	default:
		return 500.0
	}
}

func CheckTransition(u, nu, x float64) (bool, float64, error) {
	if err := abortThetaContext(); err != nil {
		return false, 0, err
	}
	reTheta, err := MomentumThicknessReynolds(u, nu, x)
	if err != nil {
		return false, 0, err
	}
	crit := TransitionReTheta("default")
	return reTheta >= crit, reTheta, nil
}

func GrowthRate(u, nu, x float64) (float64, error) {
	if u <= 0 || nu <= 0 || x <= 0 {
		return 0, ErrBadInput
	}
	reX := reynolds.Local(u, nu, x)
	return 0.664 / (2.0 * math.Sqrt(reX)), nil
}

func EntrainmentVelocity(u, nu, x float64) (float64, error) {
	if u <= 0 || nu <= 0 || x <= 0 {
		return 0, ErrBadInput
	}
	reX := reynolds.Local(u, nu, x)
	dDeltaDx := 5.0 / (2.0 * math.Sqrt(reX))
	return u * dDeltaDx * 0.344, nil
}

func VerifyThwaites(u, nu, x float64) (float64, error) {
	if u <= 0 || nu <= 0 || x <= 0 {
		return 0, ErrBadInput
	}
	theta2 := 0.45 * nu * x / u
	return math.Sqrt(theta2), nil
}

func ShearStressIntegral(u, nu, rho, l float64, n int) (float64, error) {
	if u <= 0 || nu <= 0 || rho <= 0 || l <= 0 {
		return 0, ErrBadInput
	}
	if n <= 0 {
		n = 100
	}
	dx := l / float64(n)
	sum := 0.0
	for i := 1; i <= n; i++ {
		x := float64(i) * dx
		reX := reynolds.Local(u, nu, x)
		cf := 0.664 / math.Sqrt(reX)
		tau := cf * 0.5 * rho * u * u
		sum += tau * dx
	}
	return sum, nil
}
