package metrics

import (
	"sync"
	"time"
)

type Metrics struct {
	Total   int
	Success int
	Fail    int
	Latencies []time.Duration
	Mutex   sync.Mutex
	Live chan string
}

func (m *Metrics) IncSuccess() {
	m.Mutex.Lock()
	m.Success++
	m.Total++
	m.Mutex.Unlock()
}

func (m *Metrics) IncFail() {
	m.Mutex.Lock()
	m.Fail++
	m.Total++
	m.Mutex.Unlock()
}

func (m *Metrics) AddLatency(d time.Duration) {
	m.Mutex.Lock()
	m.Latencies = append(m.Latencies, d)
	m.Mutex.Unlock()
}

func NewMetrics() *Metrics {
	return &Metrics{
		Live: make(chan string, 1000),
	}
}