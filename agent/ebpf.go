package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/perf"
)

type FileEvent struct {
	Pid      uint32 `json:"pid"`
	Command  string `json:"comm"`
	Filename string `json:"filename"`
}

func runEBPF(events chan<- Event) error {
	spec, err := ebpf.LoadCollectionSpec("bpf/filemon_bpfel.o")
	if err != nil {
		return fmt.Errorf("loading ebpf program: %v", err)
	}

	coll, err := ebpf.NewCollection(spec)
	if err != nil {
		return fmt.Errorf("creating ebpf collection: %v", err)
	}
	defer coll.Close()

	rd, err := perf.NewReader(coll.Maps["events"], os.Getpagesize()*8)
	if err != nil {
		return fmt.Errorf("perf reader: %v", err)
	}
	defer rd.Close()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	log.Println("[eBPF] Started listening for file open events...")
	for {
		select {
		case <-sig:
			log.Println("[eBPF] Stopping...")
			return nil
		default:
			record, err := rd.Read()
			if err != nil {
				if perf.IsClosed(err) {
					return nil
				}
				log.Printf("[eBPF] read error: %v", err)
				continue
			}

			var fe FileEvent
			if err := json.Unmarshal(record.RawSample, &fe); err != nil {
				log.Printf("[eBPF] decode error: %v", err)
				continue
			}

			events <- Event{
				AgentID: "agent-001",
				Type:    "ebpf_file_open",
				Path:    fe.Filename,
				Metadata: map[string]interface{}{
					"pid":  fe.Pid,
					"comm": fe.Command,
				},
				Time: Now(),
			}
		}
	}
}
