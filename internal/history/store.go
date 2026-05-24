package history

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/Satvik-Srivastava/blitzbench/internal/report"
)

func ensureDir() {
	os.MkdirAll("history", os.ModePerm)
}	

func SaveRun(r report.Report) (string, error) {

	ensureDir()

	timestamp := time.Now().Format("2006-01-02_15-04-05")

	filename := fmt.Sprintf("history/run-%s.json", timestamp)

	file, err := os.Create(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(r)
	if err != nil {
		return "", err
	}

	return filename, nil
}