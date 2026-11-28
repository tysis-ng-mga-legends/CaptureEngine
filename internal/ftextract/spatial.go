package ftextract

import "math"

// StatsResult holds descriptive statistics for 1D numerical feature sets.
type StatsResult struct {
	Mean float64
	Std  float64
	Min  float64
	Max  float64
	CV   float64
}

// CalcStats computes mean, sample std (ddof=1), min, max, and cv across a float64 slice.
func CalcStats(data []float64) StatsResult {
	n := len(data)
	if n == 0 {
		return StatsResult{}
	}

	minVal := data[0]
	maxVal := data[0]
	sumVal := 0.0

	for _, v := range data {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		sumVal += v
	}

	meanVal := sumVal / float64(n)

	// Sample standard deviation (ddof=1 to match Python numpy.std(ddof=1))
	stdVal := 0.0
	if n >= 2 {
		sumSquares := 0.0
		for _, v := range data {
			diff := v - meanVal
			sumSquares += diff * diff
		}
		stdVal = math.Sqrt(sumSquares / float64(n-1))
	}

	cvVal := 0.0
	if meanVal != 0.0 {
		cvVal = stdVal / meanVal
	}

	return StatsResult{
		Mean: meanVal,
		Std:  stdVal,
		Min:  minVal,
		Max:  maxVal,
		CV:   cvVal,
	}
}