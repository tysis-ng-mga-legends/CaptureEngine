package main

import (
	"capture_engine/internal/pkcapture"
	"capture_engine/internal/sender"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	device := os.Getenv("PPQOS_CAPTURE_DEVICE")
	if device == "" {
		log.Fatal("[FATAL] PPQOS_CAPTURE_DEVICE is not set. " +
			"Set it to the capture interface (e.g. export PPQOS_CAPTURE_DEVICE=wlan0). " +
			"Refusing to default to avoid capturing on the wrong interface.")
	}

	snaplen := int32(1024)
	promisc := false
	timeout := 1 * time.Second

	orchestrator := pkcapture.NewOrchestrator()
	go sender.StartFeatureStream(orchestrator)

	fmt.Printf("[*] Starting packet capture on %s...\n", device)
	err := pkcapture.PacketCapture(device, snaplen, promisc, timeout, orchestrator)
	if err != nil {
		log.Fatalf("Error capturing packets: %v", err)
	}
}