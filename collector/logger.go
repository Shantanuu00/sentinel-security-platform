package main

import (
	"log"
	"os"
)

var EventLog *log.Logger

func init() {
	file, err := os.OpenFile("collector_events.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("cannot open log file: %v", err)
	}
	EventLog = log.New(file, "[EVENT] ", log.LstdFlags)
}
