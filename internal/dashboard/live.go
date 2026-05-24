package dashboard

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Satvik-Srivastava/blitzbench/internal/server"
	"github.com/Satvik-Srivastava/blitzbench/internal/visualizer"
)

type LiveStats struct {
	Total   int
	Success int
	Fail    int
	Start   time.Time

	// 📊 RPS graph buffer (Option A)
	RPSGraph visualizer.Series
}

func StartLive(m *LiveStats, events chan string) {

	ticker := time.NewTicker(200 * time.Millisecond)

	for {
		select {

		// -------------------------
		// EVENT STREAM (from workers)
		// -------------------------
		case e := <-events:

			m.Total++

			if e == "success" {
				m.Success++
			} else if e == "fail" {
				m.Fail++
			}

			// 📊 update RPS graph
			elapsed := time.Since(m.Start).Seconds()
			if elapsed > 0 {
				rps := float64(m.Total) / elapsed
				m.RPSGraph.Add(rps)
			}

		// -------------------------
		// UI + STREAM REFRESH LOOP
		// -------------------------
		case <-ticker.C:

			// 🧹 clear terminal
			fmt.Print("\033[H\033[2J")

			// 📊 compute live RPS
			rps := float64(m.Total) / time.Since(m.Start).Seconds()

			// -------------------------
			// TERMINAL DASHBOARD
			// -------------------------
			fmt.Println("🚀 BLITZBENCH LIVE DASHBOARD")
			fmt.Println("--------------------------------")

			fmt.Println("Requests:", m.Total)
			fmt.Println("Success :", m.Success)
			fmt.Println("Fail    :", m.Fail)
			fmt.Printf("RPS     : %.2f\n", rps)

			fmt.Println("--------------------------------")

			fmt.Println("\n📈 RPS TREND")
			m.RPSGraph.Render("RPS")

			fmt.Println("--------------------------------")

			// -------------------------
			// 🌐 WEBSOCKET STREAM (WEB DASHBOARD)
			// -------------------------
			data := map[string]interface{}{
				"total":   m.Total,
				"success": m.Success,
				"fail":    m.Fail,
				"rps":     rps,
			}

			b, err := json.Marshal(data)
			if err == nil {
				server.BroadCast(string(b))
			}
		}
	}
}