package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Event struct {
	AgentID   string `json:"agent_id"`
	Type      string `json:"type"`
	Path      string `json:"path"`
	Timestamp int64  `json:"timestamp"`
	Signature string `json:"signature"`
}

var secret = []byte("replace-with-your-secret-key")

func signEvent(ev Event) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(ev.AgentID))
	mac.Write([]byte(ev.Type))
	mac.Write([]byte(ev.Path))
	mac.Write([]byte(string(ev.Timestamp)))
	return hex.EncodeToString(mac.Sum(nil))
}

func main() {
	ev := Event{
		AgentID:   "mock-agent",
		Type:      "ebpf_file_open",
		Path:      "/tmp/testfile",
		Timestamp: time.Now().Unix(),
	}
	ev.Signature = signEvent(ev)

	data, _ := json.Marshal(ev)
	resp, err := http.Post("http://localhost:8080/event", "application/json", bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	log.Println("Event sent, response code:", resp.StatusCode)
}
