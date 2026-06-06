package core

import (
	"context"
	"encoding/json"
	"os"
	"time"
)

type Config struct {
	Plugins []PluginConfig `json:"plugins"`
}

type PluginConfig struct {
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Priority  int    `json:"priority"`
	TimeoutMS int    `json:"timeout_ms"`
}

func LoadConfig(path string) (Config, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var config Config
	if err := json.Unmarshal(bytes, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}

func WatchConfig(ctx context.Context, path string, interval time.Duration, onChange func(Config) error) {
	var lastModTime time.Time

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			if !info.ModTime().After(lastModTime) {
				continue
			}

			config, err := LoadConfig(path)
			if err != nil {
				continue
			}
			if err := onChange(config); err != nil {
				continue
			}

			lastModTime = info.ModTime()
		}
	}
}
