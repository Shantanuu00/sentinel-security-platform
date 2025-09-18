package main

import (
	"fmt"
	"log"
	"os"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
)

func loadEBPFProgram(path string) (*ebpf.Collection, link.Link, error) {
	spec, err := ebpf.LoadCollectionSpec(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load eBPF spec: %w", err)
	}

	coll, err := ebpf.NewCollection(spec)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create eBPF collection: %w", err)
	}

	prog := coll.Programs["trace_execve"]
	if prog == nil {
		return nil, nil, fmt.Errorf("could not find program trace_execve")
	}

	l, err := link.Tracepoint("syscalls", "sys_enter_execve", prog, nil)
	if err != nil {
		coll.Close()
		return nil, nil, fmt.Errorf("failed to attach tracepoint: %w", err)
	}

	log.Println("✅ eBPF program successfully loaded and attached.")
	return coll, l, nil
}
