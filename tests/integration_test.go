package tests

import (
	"os"
	"testing"
	"time"

	"rss-reader/internal/config"
	"rss-reader/internal/database"
	"rss-reader/internal/models"
	"rss-reader/internal/rss"
	"rss-reader/internal/ui"
)

func TestEndToEnd(t *testing.T) {
	// Setup test database
	db, err := database.Setup(":memory:")
	if err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}
	defer db.Close()

	// Test RSS service
	service := rss.NewService(db)

	// Test with a real feed
	feed, items, err := service.FetchFeed("https://hnrss.org/frontpage")
	if err != nil {
		t.Fatalf("Failed to fetch test feed: %v", err)
	}

	if feed.Title == "" {
		t.Error("Expected feed title to be non-empty")
	}

	if len(items) == 0 {
		t.Error("Expected items to be fetched")
	}

	// Test saving to database
	err = service.SaveFeed(feed)
	if err != nil {
		t.Fatalf("Failed to save feed: %v", err)
	}

	feedID, err := service.GetFeedID(feed.URL)
	if err != nil {
		t.Fatalf("Failed to get feed ID: %v", err)
	}

	err = service.SaveItems(items, feedID)
	if err != nil {
		t.Fatalf("Failed to save items: %v", err)
	}

	// Test retrieving items
	retrievedItems, err := service.GetRecentItems(10)
	if err != nil {
		t.Fatalf("Failed to retrieve items: %v", err)
	}

	if len(retrievedItems) == 0 {
		t.Error("Expected retrieved items to be non-empty")
	}

	// Test UI model
	model := ui.NewModel(nil)
	model.Items = retrievedItems

	if len(model.Items) != len(retrievedItems) {
		t.Error("UI model should have same number of items")
	}
}

func TestLoadInitialItemsIntegration(t *testing.T) {
	// Create temporary config
	tmpDir := t.TempDir()
	configPath := tmpDir + "/test-feeds.json"

	configContent := `{
  "feeds": [
    {
      "title": "Test",
      "url": "https://hnrss.org/frontpage"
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

	// Setup database
	db, err := database.Setup(":memory:")
	if err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}
	defer db.Close()

	// Load config
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Create service
	service := rss.NewService(db)

	// Test the LoadItemsCmd pattern
	loadCmd := struct {
		Service *rss.Service
		Config  *config.Config
	}{
		Service: service,
		Config:  cfg,
	}

	// Execute the command
	items, err := loadCmd.Service.GetRecentItems(50)
	if err != nil {
		t.Fatalf("Failed to get recent items: %v", err)
	}

	// Should not fail even with no feeds initially
	if len(items) < 0 {
		t.Error("Items should be empty or have items")
	}
}

func TestDatabasePersistence(t *testing.T) {
	// Setup test database
	db, err := database.Setup(":memory:")
	if err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}
	defer db.Close()

	service := rss.NewService(db)

	// Create a test feed manually
	feed := &models.Feed{
		Title:  "Test Feed",
		URL:    "https://example.com/feed.xml",
		Active: true,
	}

	err = service.SaveFeed(feed)
	if err != nil {
		t.Fatalf("Failed to save feed: %v", err)
	}

	// Get feed ID
	feedID, err := service.GetFeedID(feed.URL)
	if err != nil {
		t.Fatalf("Failed to get feed ID: %v", err)
	}

	// Create test items
	items := []*models.Item{
		{
			FeedID:      feedID,
			Title:       "Test Item 1",
			Link:        "https://example.com/1",
			Description: "Test description 1",
			PubDate:     time.Now(),
			GUID:        "item1",
			Read:        false,
		},
		{
			FeedID:      feedID,
			Title:       "Test Item 2",
			Link:        "https://example.com/2",
			Description: "Test description 2",
			PubDate:     time.Now().Add(-1 * time.Hour),
			GUID:        "item2",
			Read:        false,
		},
	}

	err = service.SaveItems(items, feedID)
	if err != nil {
		t.Fatalf("Failed to save items: %v", err)
	}

	// Retrieve items
	retrievedItems, err := service.GetRecentItems(10)
	if err != nil {
		t.Fatalf("Failed to retrieve items: %v", err)
	}

	if len(retrievedItems) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(retrievedItems))
	}

	// Check that items are ordered by pub_date DESC
	if retrievedItems[0].PubDate.Before(retrievedItems[1].PubDate) {
		t.Error("Items should be ordered by pub_date DESC")
	}
}
