package pkcapture

import (
	"capture_engine/internal/ftextract"
	"sync"
	"time"
)

const windowSize = 7

var infrastructurePorts = map[uint16]bool{
	53:   true,
	123:  true,
	137:  true,
	138:  true,
	1900: true,
	5353: true,
	5355: true,
}

type PacketData struct {
	SourceIP   string `json:"source_ip"`
	SourcePort uint16 `json:"source_port"`
	Protocol   string `json:"proto"`
	Timestamp  int64  `json:"timestamp"` // Microseconds
	PayloadLen int    `json:"payload_len"`
	IsTCPSYN   bool   `json:"-"`
}

type TelemetryData struct {
	T0Micro       int64 `json:"t0_us"`
	TWindowMicro  int64 `json:"t_window_us"`
	TExtractMicro int64 `json:"t_extract_us"`
	TGoSendMicro  int64 `json:"t_go_send_us"`
}

type FlowBatch struct {
	ID        FlowID             `json:"flow_id"`
	Protocol  string             `json:"protocol"`
	Features  ftextract.Features `json:"features"`
	Telemetry TelemetryData      `json:"telemetry"`
}

type FlowOrchestrator struct {
	mu              sync.Mutex
	ActiveSequence  map[FlowID][]PacketData
	ProcessedFlows  map[FlowID]bool
	OutboundChannel chan FlowBatch
}

func NewOrchestrator() *FlowOrchestrator {
	return &FlowOrchestrator{
		ActiveSequence:  make(map[FlowID][]PacketData),
		ProcessedFlows:  make(map[FlowID]bool),
		OutboundChannel: make(chan FlowBatch, 100),
	}
}

func (fo *FlowOrchestrator) IncrementPacketCount(flowID FlowID, packet PacketData) {
	if infrastructurePorts[flowID.SrcPort] || infrastructurePorts[flowID.DstPort] {
		return
	}

	canonicalID := flowID.GetNormalized()

	fo.mu.Lock()
	defer fo.mu.Unlock()

	// Once a flow window is completed, skip further packets for it
	if fo.ProcessedFlows[canonicalID] {
		return
	}

	// TCP Admission Gate: only admit fresh TCP flows starting with SYN (and not ACK)
	if canonicalID.Protocol == "TCP" && len(fo.ActiveSequence[canonicalID]) == 0 && !packet.IsTCPSYN {
		return
	}

	fo.ActiveSequence[canonicalID] = append(fo.ActiveSequence[canonicalID], packet)

	if len(fo.ActiveSequence[canonicalID]) == windowSize {
		packetBatch := fo.ActiveSequence[canonicalID]
		fo.ProcessedFlows[canonicalID] = true
		delete(fo.ActiveSequence, canonicalID) // Free memory immediately

		startExtract := time.Now()

		resolvedProto := canonicalID.Protocol
		for _, p := range packetBatch {
			if p.Protocol == "TLS" || p.Protocol == "QUIC" {
				resolvedProto = p.Protocol
				break
			}
		}

		payloadLens := make([]float64, windowSize)
		isFwd := make([]bool, windowSize)
		timestampsMicro := make([]int64, windowSize)
		timestampsSec := make([]float64, windowSize)

		initiatorIP := packetBatch[0].SourceIP
		initiatorPort := packetBatch[0].SourcePort

		for i, pkt := range packetBatch {
			payloadLens[i] = float64(pkt.PayloadLen)
			isFwd[i] = (pkt.SourceIP == initiatorIP && pkt.SourcePort == initiatorPort)
			timestampsMicro[i] = pkt.Timestamp
			timestampsSec[i] = float64(pkt.Timestamp) / 1e6
		}

		features := ftextract.ExtractFeatures(payloadLens, isFwd, timestampsSec)
		extractDur := time.Since(startExtract).Microseconds()
		t0 := timestampsMicro[0]
		windowDur := timestampsMicro[windowSize-1] - t0

		completedBatch := FlowBatch{
			ID:       canonicalID,
			Protocol: resolvedProto,
			Features: features,
			Telemetry: TelemetryData{
				T0Micro:       t0,
				TWindowMicro:  windowDur,
				TExtractMicro: extractDur,
			},
		}

		fo.OutboundChannel <- completedBatch
	}
}