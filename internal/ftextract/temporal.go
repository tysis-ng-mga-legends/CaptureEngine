package ftextract

import "sort"

// GetTemporalFeatures computes IAT statistics from timestamps already converted to seconds.
func GetTemporalFeatures(feats *Features, timestamps []float64) {
	if len(timestamps) < 2 {
		feats.IatMean = 0.0
		feats.IatStd = 0.0
		feats.IatMin = 0.0
		feats.IatMax = 0.0
		feats.IatCV = 0.0
		return
	}

	sorted := make([]float64, len(timestamps))
	copy(sorted, timestamps)
	sort.Float64s(sorted)

	iats := make([]float64, len(sorted)-1)
	for i := 1; i < len(sorted); i++ {
		delta := sorted[i] - sorted[i-1]
		if delta < 0.0 {
			delta = 0.0
		}
		iats[i-1] = delta
	}

	stats := CalcStats(iats)
	feats.IatMean = stats.Mean
	feats.IatStd = stats.Std
	feats.IatMin = stats.Min
	feats.IatMax = stats.Max
	feats.IatCV = stats.CV
}