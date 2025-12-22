package utils

import (
	"fmt"
	"strings"
)

// Trasforma []float32 in una stringa tipo "[0.1, 0.2, 0.3...]"
func FormatVector(v []float32) string {
	strValues := make([]string, len(v))
	for i, val := range v {
		strValues[i] = fmt.Sprintf("%f", val)
	}
	return "[" + strings.Join(strValues, ",") + "]"
}
