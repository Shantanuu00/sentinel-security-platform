package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// Alert represents a detected security issue
type Alert struct {
	RuleID  string `json:"rule_id"`
	Message string `json:"message"`
	Event   Event  `json:"event"`
}

var alertCh = make(chan Alert, 50)

func startAlertEngine() {
	go func() {
		for alert := range alertCh {
			log.Printf("[ALERT] %s: %s (agent=%s)", alert.RuleID, alert.Message, alert.Event.AgentID)
			sendSlackAlert(alert)
		}
	}()
}

func analyzeEvent(ev Event) {
	if ev.Type == "ebpf_file_open" {
		if strings.Contains(ev.Path, "/etc/shadow") {
			alertCh <- Alert{
				RuleID:  "SUSPICIOUS_FILE_ACCESS",
				Message: "Sensitive file accessed",
				Event:   ev,
			}
		}
	}
}

func sendSlackAlert(alert Alert) {
	webhook := "https://hooks.slack.com/services/YOUR/WEBHOOK/HERE"
	payload, _ := json.Marshal(map[string]string{
		"text": ":rotating_light: ALERT: " + alert.Message + "\nAgent: " + alert.Event.AgentID + "\nPath: " + alert.Event.Path,
	})
	http.Post(webhook, "application/json", strings.NewReader(string(payload)))
}
