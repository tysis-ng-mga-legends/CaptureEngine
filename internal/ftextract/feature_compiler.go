package ftextract

// Features matches the exact Clean_L4_14 feature contract (indices 0-13).
type Features struct {
	// Index 0-4: L4 payload length statistics (bytes)
	PayloadLenMean float64 // idx 0
	PayloadLenStd  float64 // idx 1
	PayloadLenMin  float64 // idx 2
	PayloadLenMax  float64 // idx 3
	PayloadLenCV   float64 // idx 4

	// Index 5-9: Inter-arrival time statistics (seconds)
	IatMean float64 // idx 5
	IatStd  float64 // idx 6
	IatMin  float64 // idx 7
	IatMax  float64 // idx 8
	IatCV   float64 // idx 9

	// Index 10-13: Directional features
	FwdPackets       float64 // idx 10
	FwdPayloadBytes  float64 // idx 11
	RevPayloadBytes  float64 // idx 12
	DirNormAsymBytes float64 // idx 13
}

// ExtractFeatures computes the 14 Clean_L4_14 features.
// payloadLens must be L4 payload lengths in bytes; timestamps must be in seconds.
func ExtractFeatures(payloadLens []float64, isFwd []bool, timestamps []float64) Features {
	if len(payloadLens) == 0 {
		return Features{}
	}

	var feats Features

	payloadStats := CalcStats(payloadLens)
	feats.PayloadLenMean = payloadStats.Mean
	feats.PayloadLenStd = payloadStats.Std
	feats.PayloadLenMin = payloadStats.Min
	feats.PayloadLenMax = payloadStats.Max
	feats.PayloadLenCV = payloadStats.CV

	GetTemporalFeatures(&feats, timestamps)
	GetDirectionalFeatures(&feats, isFwd, payloadLens)

	return feats
}