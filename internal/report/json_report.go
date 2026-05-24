package report

import (
	"time"
	"encoding/json"
	"os"
)

type Report struct {
	URL         string        `json:"url"`
	Total       int           `json:"total_requests"`
	Success     int           `json:"success"`
	Fail        int           `json:"fail"`
	Duration    time.Duration `json:"duration"`
	RPS         float64       `json:"rps"`

	AvgLatency  time.Duration `json:"avg_latency"`
	P50         time.Duration `json:"p50_latency"`
	P95         time.Duration `json:"p95_latency"`
	P99         time.Duration `json:"p99_latency"`
}

// SaveReport writes benchmark results into a JSON file
func SaveReport(path string, r Report) error {

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(r)
}