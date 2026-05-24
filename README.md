# 🚀 BlitzBench

BlitzBench is a high-performance API Load Testing CLI tool written in Go.  
It simulates real-world traffic using concurrent workers and provides real-time observability through a terminal dashboard and WebSocket-powered web UI.

It is inspired by tools like:
- k6
- ApacheBench
- JMeter

---

# 📌 Features (Current Implementation)

## ✅ Core Load Testing Engine
- Concurrent HTTP request execution
- Configurable:
  - URL
  - Number of requests
  - Concurrency level
  - Timeout
  - Requests per second (rate limiting)

---

## 📊 Metrics Collection
- Total requests
- Successful requests
- Failed requests
- Request latency tracking
- Percentile latency:
  - p50
  - p95
  - p99

---

## ⚡ Rate Limiting
Supports controlled traffic generation using token bucket algorithm.

---

## 📈 Real-Time Terminal Dashboard (Phase 3)
- Live updating CLI dashboard
- Requests / Success / Fail counters
- RPS calculation
- ASCII RPS trend graph
- Auto-refresh every 200ms

---

## 🌐 WebSocket Live Streaming
- Real-time metrics streaming from backend
- JSON-based event broadcasting
- Designed for frontend dashboards (React)

---

## 📊 Reporting System
After execution, BlitzBench generates:

- JSON report (`report.json`)
- CSV report (`report.csv`)
- Benchmark history files (`/history`)

---

# 🧱 Project Structure

```bash
blitzbench/
│
├── cmd/
│   └── blitzbench/          # CLI entry point
│
├── internal/
│   ├── load/                # Worker pool (HTTP execution)
│   ├── metrics/             # Metrics collection & stats
│   ├── dashboard/           # Live terminal dashboard + WS stream
│   ├── server/              # WebSocket hub implementation
│   ├── httpclient/          # HTTP client wrapper
│   ├── report/              # JSON + CSV report generation
│   ├── history/             # Benchmark run storage
│   └── visualizer/          # ASCII graph rendering
│
└── README.md
```

---

# ⚙️ Installation

```bash
git clone https://github.com/your-username/blitzbench.git
cd blitzbench
go mod tidy
```
---
# 🚀 Usage
Basic Load Test
```bash
go run ./cmd/blitzbench \
  --url https://jsonplaceholder.typicode.com/posts \
  --requests 100 \
  --concurrency 10
```
With Rate Limiting (RPS Control)
```bash
go run ./cmd/blitzbench \
  --url https://jsonplaceholder.typicode.com/posts \
  --requests 200 \
  --concurrency 20 \
  --rps 50
```
---

# 📊 Output Example
Terminal Dashboard

```bash
🚀 BLITZBENCH LIVE DASHBOARD
----------------------------------------
Requests: 120
Success : 118
Fail    : 2
RPS     : 34.22
----------------------------------------

📈 RPS TREND
RPS: ▂▃▄▅▆▇█▇▆▅▄▃
```
Final Report Output
```bash
URL: https://jsonplaceholder.typicode.com/posts
Total Requests: 100
Success: 100
Failed: 0
Duration: 1.2s
RPS: 83.3

Latency:
- Avg: 42ms
- P50: 38ms
- P95: 90ms
- P99: 110ms
```
---

# 🌐 Web Dashboard (Live Streaming)

BlitzBench streams live metrics via WebSocket:

```bash
ws://localhost:8080/ws
```
Payload example:
```bash
{
  "total": 120,
  "success": 118,
  "fail": 2,
  "rps": 34.5
}
```

This can be consumed by any frontend (React dashboard recommended).
---

#  🧠 Architecture (Current Phase)

```bash
CLI Input
   ↓
Rate Limiter
   ↓
Worker Pool (Goroutines)
   ↓
Metrics Engine
   ↓
┌───────────────┬────────────────┐
│ Terminal UI   │ WebSocket Hub  │
└───────────────┴────────────────┘
        ↓                 ↓
   ASCII Graphs     React Dashboard

```
---

# 🚧 Current Limitations (Known)

- No distributed load generation yet
- No Prometheus exporter yet
- Web dashboard UI is basic (React integration in progress)
- No persistent database storage yet
---
# 🔥 Roadmap (Next Phases)
Phase 4 (Planned)
- Prometheus /metrics endpoint
- Grafana integration
- Advanced React charts (RPS, latency, error spikes)

Phase 5 (Future)
- Multi-node distributed load testing
- Authentication + API tokens
- Cloud benchmarking mode