package report

import (
	"encoding/csv"
	"os"
	"strconv"
)

func SaveCSV(path string, r Report) error {

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// headers
	writer.Write([]string{
		"url",
		"total",
		"success",
		"fail",
		"duration",
		"rps",
		"avg_latency",
		"p50",
		"p95",
		"p99",
	})

	writer.Write([]string{
		r.URL,
		strconv.Itoa(r.Total),
		strconv.Itoa(r.Success),
		strconv.Itoa(r.Fail),
		r.Duration.String(),
		strconv.FormatFloat(r.RPS, 'f', 2, 64),
		r.AvgLatency.String(),
		r.P50.String(),
		r.P95.String(),
		r.P99.String(),
	})

	return nil
}