package main

import (
	"log"

	"github.com/cilium/ebpf/perf"
)

func readEBPFEvents(events *perf.Reader) {
	for {
		record, err := events.Read()
		if err != nil {
			log.Printf("error reading eBPF events: %v", err)
			continue
		}
		if record.LostSamples > 0 {
			log.Printf("⚠️ Lost %d samples", record.LostSamples)
			continue
		}
		log.Printf("🔍 eBPF event: %v", record.RawSample)
	}
}
