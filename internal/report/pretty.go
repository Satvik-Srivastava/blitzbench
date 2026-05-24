package report

import (
	"fmt"
	"strings"
)

func PrintPretty(r Report) {

	rows := [][]string{
		{"URL", r.URL},
		{"Total Requests", fmt.Sprintf("%d", r.Total)},
		{"Success", fmt.Sprintf("%d", r.Success)},
		{"Failed", fmt.Sprintf("%d", r.Fail)},
		{"Duration", r.Duration.String()},
		{"RPS", fmt.Sprintf("%.2f", r.RPS)},
		{"Avg Latency", r.AvgLatency.String()},
		{"P50", r.P50.String()},
		{"P95", r.P95.String()},
		{"P99", r.P99.String()},
	}

	fmt.Println("\n+----------------+-------------------------+")

	for _, row := range rows {
		key := padRight(row[0], 16)
		value := row[1]
		fmt.Printf("| %s | %-23s |\n", key, value)
	}

	fmt.Println("+----------------+-------------------------+")
}

func padRight(str string, length int) string {
	if len(str) >= length {
		return str
	}
	return str + strings.Repeat(" ", length-len(str))
}