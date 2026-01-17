package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type FeedConfig struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Settings struct {
	RefreshIntervalMinutes int `json:"refresh_interval_minutes"`
	MaxItemsPerFeed        int `json:"max_items_per_feed"`
}

type Config struct {
	Feeds    []FeedConfig `json:"feeds"`
	Settings Settings     `json:"settings"`
}

func LoadConfig(path string) (*Config, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
