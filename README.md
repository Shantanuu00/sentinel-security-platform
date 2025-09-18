# 🛡️ Sentinel: Real-Time Linux Security Telemetry Platform

Sentinel is a **production-grade, real-time security monitoring system** built in **Go + eBPF + React**.  
It captures **system calls, file modifications, and suspicious activity** at kernel level, securely streams them to a central collector, and provides a **real-time web dashboard** for visualization.

---

## 🚀 Features

- **eBPF-powered kernel monitoring** – capture `execve` syscalls and file modifications with minimal overhead
- **Secure telemetry channel** – TLS + HMAC authentication to prevent tampering
- **Batch processing** – efficient transfer of events for high throughput
- **Fallback mode** – user-space monitoring when eBPF is unavailable
- **React + WebSocket dashboard** – live charts, alerts, and event streams
- **Production-ready practices** – structured logging, config-driven, modular code

---

## 🏗️ Architecture

![Architecture](architecture.png)

**Workflow:**
1. **Agent** loads eBPF programs → captures events → signs & batches them → sends to Collector.
2. **Collector** verifies HMAC, processes events, stores them in DB, pushes to WebSocket clients.
3. **Dashboard** listens for events and displays live security insights.

---

## 📂 Folder Structure

├── agent/
│ ├── main.go
│ ├── config.yaml
│ ├── ebpf_loader.go
│ ├── ebpf_reader.go
│ ├── ebpf_fallback.go
│ └── bpf/
│ ├── execsnoop.bpf.c
│ └── filemon.bpf.c
├── collector/
│ ├── main.go
│ ├── logger.go
│ └── middleware.go
├── dashboard/
│ ├── src/
│ │ ├── App.jsx
│ │ └── components/
│ │ └── EventTable.jsx
│ └── vite.config.js
├── tests/
│ └── collector_test.go
├── config/
│ └── config.go
├── LICENSE
├── .gitignore
└── README.md




---

## 🛠️ Setup & Run

### 1. Prerequisites
- **Linux machine** with kernel ≥ 5.8 (for eBPF)
- **Go 1.21+**
- **Node.js 18+** (for dashboard)

### 2. Build & Run Collector

```bash
cd collector
go mod tidy
go run main.go
Collector runs on https://localhost:8443
3. Build & Run Agent
cd agent
go mod tidy
go run main.go
Agent will:

Load eBPF programs

Monitor syscalls

Send events to collector

4. Run Dashboard
cd dashboard
npm install
npm run dev

Open http://localhost:5173
