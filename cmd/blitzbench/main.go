package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/spf13/pflag"
	"golang.org/x/time/rate"

	"github.com/Satvik-Srivastava/blitzbench/internal/httpclient"
	"github.com/Satvik-Srivastava/blitzbench/internal/load"
	"github.com/Satvik-Srivastava/blitzbench/internal/metrics"
	"github.com/Satvik-Srivastava/blitzbench/internal/report"
	"github.com/Satvik-Srivastava/blitzbench/internal/history"
	"github.com/Satvik-Srivastava/blitzbench/internal/dashboard"
	
)

func averageLatency(m *metrics.Metrics) time.Duration {
	m.Mutex.Lock()
	defer m.Mutex.Unlock()

	var total time.Duration

	for _, v := range m.Latencies {
		total += v
	}

	if len(m.Latencies) == 0 {
		return 0
	}

	return total / time.Duration(len(m.Latencies))
}

func main() {

	// -------------------------
	// CLI FLAGS
	// -------------------------
	var (
		url         string
		requests    int
		concurrency int
		timeout     time.Duration
		rps         int
	)

	pflag.StringVar(&url, "url", "", "Target URL")
	pflag.IntVar(&requests, "requests", 100, "Total requests")
	pflag.IntVar(&concurrency, "concurrency", 10, "Workers")
	pflag.DurationVar(&timeout, "timeout", 5*time.Second, "Timeout")
	pflag.IntVar(&rps, "rps", 0, "Requests per second (0 = unlimited)")
	pflag.Parse()
	
	client := httpclient.NewClient(timeout)

	jobs := make(chan string, requests)

	var limiter *rate.Limiter
	if rps > 0 {
		limiter = rate.NewLimiter(rate.Limit(rps), rps)
	}

	var wg sync.WaitGroup
	m := &metrics.Metrics{}

	start := time.Now()

		live := &dashboard.LiveStats{
		Start:     time.Now(),
		RPSGraph:  dashboard.LiveStats{}.RPSGraph,
	}

	go dashboard.StartLive(live, m.Live)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go load.Worker(i, jobs, client, m, &wg)
	}
		for i := 0; i < requests; i++ {

		if limiter != nil {
			_ = limiter.Wait(context.Background())
		}

		jobs <- url
	}

	close(jobs)
	wg.Wait()

	duration := time.Since(start)
	avg := averageLatency(m)

		r := report.Report{
		URL:     url,
		Total:   m.Total,
		Success: m.Success,
		Fail:    m.Fail,

		Duration: duration,
		RPS:      float64(m.Total) / duration.Seconds(),

		AvgLatency: avg,
		P50:        m.GetPercentile(50),
		P95:        m.GetPercentile(95),
		P99:        m.GetPercentile(99),
	}

		if err := report.SaveReport("report.json", r); err != nil {
		fmt.Println("Failed to save report:", err)
	}

	file, err := history.SaveRun(r)
	if err != nil {
		fmt.Println("Failed to save history:", err)
	} else {
		fmt.Println("📚 History saved:", file)
	}

	if err := report.SaveCSV("report.csv", r); err != nil {
		fmt.Println("Failed to save CSV:", err)
	} else {
		fmt.Println("📊 CSV saved to report.csv")
	}

		fmt.Println("\n🚀 BLITZBENCH RESULTS")
	report.PrintPretty(r)

	fmt.Println("\n📊 SUMMARY")
	fmt.Println("Total Requests:", m.Total)
	fmt.Println("Success:", m.Success)
	fmt.Println("Failed:", m.Fail)
	fmt.Println("Duration:", duration)
	fmt.Printf("RPS: %.2f\n", float64(m.Total)/duration.Seconds())

	fmt.Println("\n⏱ LATENCY STATS")
	fmt.Println("Avg:", avg)
	fmt.Println("p50:", m.GetPercentile(50))
	fmt.Println("p95:", m.GetPercentile(95))
	fmt.Println("p99:", m.GetPercentile(99))
}