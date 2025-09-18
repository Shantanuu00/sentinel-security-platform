package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

var db *sql.DB
var hmacKey = []byte("supersecretkey") // 🔑 must match agent key

// Event represents telemetry data sent from agents
type Event struct {
	AgentID   string `json:"agent_id"`
	Timestamp int64  `json:"timestamp"`
	Type      string `json:"type"`
	Path      string `json:"path"`
	Signature string `json:"signature"`
}

// signEvent generates HMAC for an Event (used for validation)
func signEvent(ev Event) string {
	mac := hmac.New(sha256.New, hmacKey)
	io.WriteString(mac, ev.AgentID)
	io.WriteString(mac, fmt.Sprintf("%d", ev.Timestamp))
	io.WriteString(mac, ev.Type)
	io.WriteString(mac, ev.Path)
	return hex.EncodeToString(mac.Sum(nil))
}

// handleEvent receives events from agents
func handleEvent(w http.ResponseWriter, r *http.Request) {
	var ev Event
	if err := json.NewDecoder(r.Body).Decode(&ev); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	expected := signEvent(ev)
	if !hmac.Equal([]byte(expected), []byte(ev.Signature)) {
		http.Error(w, "invalid signature", http.StatusForbidden)
		return
	}

	_, err := db.Exec(
		`INSERT INTO events (agent_id, ts, type, path)
		 VALUES ($1, to_timestamp($2), $3, $4)`,
		ev.AgentID, ev.Timestamp, ev.Type, ev.Path,
	)
	if err != nil {
		log.Printf("db insert: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	// 🔥 NEW: Analyze event for suspicious activity
	analyzeEvent(ev)

	w.WriteHeader(http.StatusNoContent)
}

// health endpoint (optional)
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func main() {
	// Connect to Postgres
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/aegis?sslmode=disable"
	}
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("[collector] Connected to Postgres")

	// Start alert engine BEFORE HTTP server
	startAlertEngine()

	http.HandleFunc("/event", handleEvent)
	http.HandleFunc("/health", handleHealth)

	log.Println("[collector] listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
