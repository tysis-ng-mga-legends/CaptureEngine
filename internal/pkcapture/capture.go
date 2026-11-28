package pkcapture

import (
	"fmt"
	"log"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

func PacketCapture(device string, snaplen int32, promisc bool, timeout time.Duration, orchestrator *FlowOrchestrator) error {
	handle, err := pcap.OpenLive(device, snaplen, promisc, timeout)
	if err != nil {
		return fmt.Errorf("error opening device %s: %v", device, err)
	}
	defer handle.Close()

	// Dual-stack filter for IPv4 and IPv6
	err = handle.SetBPFFilter("(ip or ip6) and not broadcast and not multicast")
	if err != nil {
		log.Printf("Warning: failed to set BPF filter: %v", err)
	}

	done := make(chan struct{})
	defer close(done)

	// Periodic libpcap drop stats logging
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				stats, err := handle.Stats()
				if err != nil {
					log.Printf("[PCAP STATS] error reading stats: %v", err)
					continue
				}
				if stats.PacketsDropped > 0 {
					log.Printf("[PCAP WARN] recv=%d drop=%d ifdrop=%d",
						stats.PacketsReceived, stats.PacketsDropped, stats.PacketsIfDropped)
				} else {
					log.Printf("[PCAP STATS] recv=%d drop=%d ifdrop=%d",
						stats.PacketsReceived, stats.PacketsDropped, stats.PacketsIfDropped)
				}
			}
		}
	}()

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	for packet := range packetSource.Packets() {
		metadata := packet.Metadata()
		flowID, protoType, _, payloadLen, isTCPSYN := ClassifyAndFilterPacket(packet)
		if protoType == "" {
			continue
		}

		packetData := PacketData{
			SourceIP:   flowID.SrcIP,
			SourcePort: flowID.SrcPort,
			Protocol:   string(protoType),
			Timestamp:  int64(metadata.Timestamp.UnixMicro()),
			PayloadLen: payloadLen,
			IsTCPSYN:   isTCPSYN,
		}

		orchestrator.IncrementPacketCount(flowID, packetData)
	}
	return nil
}

func ClassifyAndFilterPacket(packet gopacket.Packet) (FlowID, ProtocolType, bool, int, bool) {
	var flowID FlowID
	netlayer := packet.NetworkLayer()
	if netlayer == nil {
		return flowID, "", false, 0, false
	}
	netflow := netlayer.NetworkFlow()
	flowID.SrcIP = netflow.Src().String()
	flowID.DstIP = netflow.Dst().String()

	if tcpLayer := packet.Layer(layers.LayerTypeTCP); tcpLayer != nil {
		tcp, _ := tcpLayer.(*layers.TCP)
		flowID.SrcPort = uint16(tcp.SrcPort)
		flowID.DstPort = uint16(tcp.DstPort)
		flowID.Protocol = "TCP"
		payload := tcp.Payload
		payloadLen := len(payload)
		isTCPSYN := tcp.SYN && !tcp.ACK

		if isTLS(payload) {
			if isTLSAppData(payload) {
				return flowID, ProtoTLS, true, payloadLen, isTCPSYN
			}
			return flowID, ProtoTLS, false, payloadLen, isTCPSYN
		}
		if isPlainTCPAppData(tcp) {
			return flowID, ProtoTCP, true, payloadLen, isTCPSYN
		}
		return flowID, ProtoTCP, false, payloadLen, isTCPSYN

	} else if udpLayer := packet.Layer(layers.LayerTypeUDP); udpLayer != nil {
		udp, _ := udpLayer.(*layers.UDP)
		flowID.SrcPort = uint16(udp.SrcPort)
		flowID.DstPort = uint16(udp.DstPort)
		flowID.Protocol = "UDP"
		payload := udp.Payload
		payloadLen := len(payload)

		if isQUIC(payload) {
			if isQUICAppData(payload) {
				return flowID, ProtoQUIC, true, payloadLen, false
			}
			return flowID, ProtoQUIC, false, payloadLen, false
		}
		if len(payload) > 0 {
			return flowID, ProtoUDP, true, payloadLen, false
		}
		return flowID, ProtoUDP, false, payloadLen, false
	}
	return flowID, "", false, 0, false
}