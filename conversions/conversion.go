package conversions

import (
	"errors"
	"strconv"
)

func StringToFloat(strings []string) ([]float64, error) {
	var floats []float64
	for _, strVal := range strings {
		float, err := strconv.ParseFloat(strVal, 64)
		if err != nil {
			return nil, errors.New(" conversion type error: cannot convert value ")
		}
		floats = append(floats, float)
	}
	return floats, nil
}
