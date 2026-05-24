package metrics

import (
	"sort"
	"time"
)

func (m *Metrics) GetPercentile(p float64) time.Duration {
	m.Mutex.Lock()
	defer m.Mutex.Unlock()

	if len(m.Latencies) == 0 {
		return 0
	}

	sort.Slice(m.Latencies, func(i, j int) bool {
		return m.Latencies[i] < m.Latencies[j]
	})

	index := int((p / 100.0) * float64(len(m.Latencies)))

	if index >= len(m.Latencies) {
		index = len(m.Latencies) - 1
	}

	return m.Latencies[index]
}