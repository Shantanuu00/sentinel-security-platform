package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Event struct {
	AgentID   string                 `json:"agent_id"`
	Type      string                 `json:"type"`
	Path      string                 `json:"path,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Time      time.Time              `json:"time"`
	Signature string                 `json:"signature,omitempty"`
}

// Event buffer & batching
var (
	eventCh   = make(chan Event, 100)
	batchSize = 10
	serverURL = "http://localhost:8080/event"
	secretKey = "replace-with-your-secret-key"
)

func signEvent(ev *Event) {
	evCopy := *ev
	evCopy.Signature = ""
	payload, _ := json.Marshal(evCopy)

	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write(payload)
	ev.Signature = hex.EncodeToString(mac.Sum(nil))
}

func sendBatch(events []Event) {
	data, _ := json.Marshal(events)
	resp, err := http.Post(serverURL, "application/json", bytes.NewReader(data))
	if err != nil {
		log.Printf("[Agent] send error: %v", err)
		return
	}
	resp.Body.Close()
}

func Now() time.Time {
	return time.Now().UTC()
}

func main() {
	log.Println("[Agent] starting...")
	var wg sync.WaitGroup

	// Handle SIGINT/SIGTERM clean exit
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// ---- ✅ START eBPF MONITOR ----
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := runEBPF(eventCh); err != nil {
			log.Printf("[Agent] eBPF error: %v", err)
		}
	}()
	// ---- ✅ END eBPF MONITOR ----

	// Batching sender
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		var buffer []Event
		for {
			select {
			case ev := <-eventCh:
				signEvent(&ev)
				buffer = append(buffer, ev)
				if len(buffer) >= batchSize {
					sendBatch(buffer)
					buffer = nil
				}
			case <-ticker.C:
				if len(buffer) > 0 {
					sendBatch(buffer)
					buffer = nil
				}
			case <-stop:
				log.Println("[Agent] shutting down...")
				if len(buffer) > 0 {
					sendBatch(buffer)
				}
				return
			}
		}
	}()

	wg.Wait()
	log.Println("[Agent] exited cleanly.")
}
