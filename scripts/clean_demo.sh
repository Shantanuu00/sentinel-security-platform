#!/bin/bash
echo "[DEMO] Stopping containers..."
docker-compose down

echo "[DEMO] Removing volumes..."
docker volume rm project-root_db_data

echo "[DEMO] Cleaned up!"
