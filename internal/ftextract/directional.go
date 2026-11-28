package ftextract

// GetDirectionalFeatures computes forward packet count, directional L4 payload bytes,
// and normalized byte asymmetry.
func GetDirectionalFeatures(feats *Features, isFwd []bool, payloadLens []float64) {
	var fwdPkts float64
	var fwdBytes, revBytes float64

	n := len(isFwd)
	for i := 0; i < n; i++ {
		plen := 0.0
		if i < len(payloadLens) {
			plen = payloadLens[i]
		}

		if isFwd[i] {
			fwdPkts++
			fwdBytes += plen
		} else {
			revBytes += plen
		}
	}

	feats.FwdPackets = fwdPkts
	feats.FwdPayloadBytes = fwdBytes
	feats.RevPayloadBytes = revBytes

	totalBytes := fwdBytes + revBytes
	if totalBytes != 0.0 {
		feats.DirNormAsymBytes = (fwdBytes - revBytes) / totalBytes
	} else {
		feats.DirNormAsymBytes = 0.0
	}
}