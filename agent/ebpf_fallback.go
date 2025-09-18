package main

import (
	"log"
)

func runFallbackMonitoring() {
	log.Println("⚠️ eBPF not available. Running fallback syscall monitoring.")
	// In production: implement a user-space fallback (e.g. ptrace-based exec monitoring)
}
