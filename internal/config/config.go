package config

import (
	"encoding/json"
	"os"
	"time"
)

type Config struct {
	URL         string        `json:"url"`
	Requests    int           `json:"requests"`
	Concurrency int           `json:"concurrency"`
	RPS         int           `json:"rps"`
	Timeout     time.Duration `json:"timeout"`
}

func Load(path string) (*Config, error) {

	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = json.Unmarshal(file, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}