package threshold

const DefaultReL = 5.0e5

func IsLaminar(reL, threshold float64) bool {
	return reL <= threshold
}

func Status(reL, threshold float64) string {
	if IsLaminar(reL, threshold) {
		return "laminar"
	}
	return "transitioned"
}
