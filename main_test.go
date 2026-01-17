package main

import (
	"rss-reader/internal/config"
	"rss-reader/internal/database"
	"rss-reader/internal/rss"
	"testing"
)

func TestLoadInitialItems(t *testing.T) {
	db, err := database.Setup(":memory:")
	if err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}
	defer db.Close()

	service := rss.NewService(db)
	cfg := &config.Config{
		Feeds: []config.FeedConfig{
			{Title: "Test", URL: "https://hnrss.org/frontpage"},
		},
	}

	items, err := loadInitialItems(service, cfg)
	if err != nil {
		t.Fatalf("Failed to load items: %v", err)
	}

	// Should have items from the feed
	if len(items) == 0 {
		t.Error("Expected items to be loaded")
	}
}
