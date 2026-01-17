package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "feeds.json")

	configContent := `{
  "feeds": [
    {
      "title": "Test Feed",
      "url": "https://example.com/feed.xml"
    }
  ],
  "settings": {
    "refresh_interval_minutes": 30,
    "max_items_per_feed": 50
  }
}`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(cfg.Feeds) != 1 {
		t.Errorf("Expected 1 feed, got %d", len(cfg.Feeds))
	}

	if cfg.Settings.RefreshIntervalMinutes != 30 {
		t.Errorf("Expected 30 minutes, got %d", cfg.Settings.RefreshIntervalMinutes)
	}
}
