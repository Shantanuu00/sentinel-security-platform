package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"yourmodule/agent" // replace with actual module path
)

func TestSignEvent(t *testing.T) {
	ev := agent.Event{
		AgentID: "agent-001",
		Type:    "ebpf_file_open",
		Path:    "/tmp/testfile",
	}
	ev.Signature = agent.Sign(ev)

	if ev.Signature == "" {
		t.Fatal("Signature should not be empty")
	}
}

func TestMockSendEvent(t *testing.T) {
	ev := agent.Event{
		AgentID: "agent-001",
		Type:    "ebpf_file_open",
		Path:    "/tmp/testfile",
	}
	ev.Signature = agent.Sign(ev)

	data, _ := json.Marshal(ev)
	req := httptest.NewRequest("POST", "/mock", bytes.NewReader(data))
	w := httptest.NewRecorder()

	// call a dummy handler to simulate send
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
	})
	handler.ServeHTTP(w, req)

	if w.Code != 204 {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}
