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
			start := time.Now()

			resp, err := client.Get(url)
			duration := time.Since(start)

			m.AddLatency(duration)
		if err != nil {
			m.IncFail()
			continue
		}
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			m.IncSuccess()
		} else {
			m.IncFail()
		}
	}
}