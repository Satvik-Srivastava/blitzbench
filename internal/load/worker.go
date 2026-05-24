package load

import (
	"net/http"
	"sync"
	"time"

	"github.com/Satvik-Srivastava/blitzbench/internal/metrics"
)

func Worker(id int, jobs <-chan string, client *http.Client, m *metrics.Metrics, wg *sync.WaitGroup) {
	defer wg.Done()

	for url := range jobs {

		// -------------------------
		// REQUEST START
		// -------------------------
		start := time.Now()

		// 🔴 notify dashboard: request started
		if m.Live != nil {
			m.Live <- "request"
		}

		resp, err := client.Get(url)

		duration := time.Since(start)

		// latency always recorded
		m.AddLatency(duration)

		// -------------------------
		// ERROR HANDLING
		// -------------------------
		if err != nil {

			m.IncFail()

			// 🔴 notify dashboard: fail
			if m.Live != nil {
				m.Live <- "fail"
			}

			continue
		}

		// ensure body close
		resp.Body.Close()

		// -------------------------
		// STATUS HANDLING
		// -------------------------
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {

			m.IncSuccess()

			// 🟢 notify dashboard: success
			if m.Live != nil {
				m.Live <- "success"
			}

		} else {

			m.IncFail()

			// 🔴 notify dashboard: fail
			if m.Live != nil {
				m.Live <- "fail"
			}
		}
	}
}