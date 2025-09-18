package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"yourmodule/collector" // <-- replace with actual module path
)

func TestHandleEvent_ValidSignature(t *testing.T) {
	ev := collector.Event{
		AgentID: "test-agent",
		Type:    "ebpf_file_open",
		Path:    "/tmp/testfile",
	}

	ev.Signature = collector.Sign(ev) // use same function as main code

	body, _ := json.Marshal(ev)
	req := httptest.NewRequest("POST", "/event", bytes.NewReader(body))
	w := httptest.NewRecorder()

	collector.HandleEvent(w, req)

	if w.Code != 204 {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}
