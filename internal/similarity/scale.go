package similarity

import "math"

func sqrt(v float64) float64 { return math.Sqrt(v) }

func WallGradient() float64 { return WallShearConstant }

func MomentumCoefficient() float64 { return MomentumConstant }
