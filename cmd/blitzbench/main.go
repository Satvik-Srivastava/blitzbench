package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/spf13/pflag"

	"github.com/Satvik-Srivastava/blitzbench/internal/httpclient"
	"github.com/Satvik-Srivastava/blitzbench/internal/load"
	"github.com/Satvik-Srivastava/blitzbench/internal/metrics"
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

	var (
		url         string
		requests    int
		concurrency int
		timeout     time.Duration
	)

	pflag.StringVar(&url, "url", "", "Target URL")
	pflag.IntVar(&requests, "requests", 100, "Total requests")
	pflag.IntVar(&concurrency, "concurrency", 10, "Workers")
	pflag.DurationVar(&timeout, "timeout", 5*time.Second, "Timeout")
	pflag.Parse()

	client := httpclient.NewClient(timeout)

	jobs := make(chan string, requests)

	var wg sync.WaitGroup
	m := &metrics.Metrics{}

	start := time.Now()

	// start workers
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go load.Worker(i, jobs, client, m, &wg)
	}

	// send jobs
	for i := 0; i < requests; i++ {
		jobs <- url
	}
	close(jobs)

	wg.Wait()

	duration := time.Since(start)

	fmt.Println("\n📊 Results:")
	fmt.Println("Total Requests:", m.Total)
	fmt.Println("Success:", m.Success)
	fmt.Println("Failed:", m.Fail)
	fmt.Println("Time Taken:", duration)
	fmt.Println("Req/sec:", float64(m.Total)/duration.Seconds())

	fmt.Println("\n⏱ Latency Stats:")
	fmt.Println("Avg latency:", averageLatency(m))
	fmt.Println("p50 latency:", m.GetPercentile(50))
	fmt.Println("p95 latency:", m.GetPercentile(95))
	fmt.Println("p99 latency:", m.GetPercentile(99))
}