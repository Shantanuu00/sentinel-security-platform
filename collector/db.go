package main

import (
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func initDB(dsn string) *sqlx.DB {
	var db *sqlx.DB
	var err error

	// Retry loop to wait for DB
	for i := 0; i < 10; i++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			break
		}
		log.Printf("waiting for DB: %v", err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("cannot connect to DB: %v", err)
	}

	schema := `
CREATE TABLE IF NOT EXISTS events (
	id SERIAL PRIMARY KEY,
	agent_id TEXT,
	event_type TEXT,
	path TEXT,
	metadata JSONB,
	ev_time TIMESTAMP
);`

	_, err = db.Exec(schema)
	if err != nil {
		log.Fatalf("cannot create schema: %v", err)
	}
	return db
}
