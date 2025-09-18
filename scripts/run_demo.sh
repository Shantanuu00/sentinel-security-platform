#!/bin/bash
# This script runs a full demo locally

echo "[DEMO] Building docker containers..."
docker-compose build

echo "[DEMO] Starting containers..."
docker-compose up -d

sleep 5

echo "[DEMO] Sending 5 mock events..."
for i in {1..5}; do
    go run scripts/mock_agent.go
done

echo "[DEMO] You can now open the dashboard at http://localhost:5173"
echo "[DEMO] Logs will be visible via 'docker-compose logs -f collector agent'"
