package main

import "time"

// EventModel maps DB rows for /list API
type EventModel struct {
	ID       int       `db:"id" json:"id"`
	AgentID  string    `db:"agent_id" json:"agent_id"`
	Type     string    `db:"event_type" json:"type"`
	Path     string    `db:"path" json:"path"`
	Metadata string    `db:"metadata" json:"metadata"`
	Time     time.Time `db:"ev_time" json:"time"`
}
