package format

import (
	"fmt"
	"strings"
)

func Sci(v float64) string {
	return fmt.Sprintf("%.4g", v)
}

func Fixed(v float64, dec int) string {
	return fmt.Sprintf("%.*f", dec, v)
}

func Row(label string, value float64) string {
	return fmt.Sprintf("%s = %s", label, Sci(value))
}

func Table(rows ...string) string {
	return strings.Join(rows, "\n")
}
