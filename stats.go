package main

import "errors"

// ErrNoData is returned by the stats functions when they are given no numbers.
// A named, exported error lets callers check for this condition with
// errors.Is instead of matching on a string.
var ErrNoData = errors.New("stats: no data points")

// Sum returns the total of all values. An empty slice sums to 0.
func Sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}

// Mean returns the arithmetic mean of values. It reports ErrNoData for an
// empty slice rather than dividing by zero (which would yield NaN).
func Mean(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, ErrNoData
	}
	return Sum(values) / float64(len(values)), nil
}

// Max returns the largest value. It reports ErrNoData for an empty slice.
func Max(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, ErrNoData
	}
	best := values[0]
	for _, v := range values[1:] {
		if v > best {
			best = v
		}
	}
	return best, nil
}
