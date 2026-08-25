package format

import "strconv"

func FormatRe(re float64) string {
	if re >= 1e6 || re <= 1e-3 {
		return strconv.FormatFloat(re, 'e', 3, 64)
	}
	return strconv.FormatFloat(re, 'f', 0, 64)
}

func FormatCoeff(c float64) string {
	return strconv.FormatFloat(c, 'g', 4, 64)
}

func FormatLength(m float64) string {
	if m < 1e-3 {
		return strconv.FormatFloat(m*1000.0, 'f', 3, 64) + " mm"
	}
	return strconv.FormatFloat(m, 'f', 4, 64) + " m"
}

func FormatPercent(frac float64) string {
	return strconv.FormatFloat(frac*100.0, 'f', 2, 64) + "%"
}

func FormatBool(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
