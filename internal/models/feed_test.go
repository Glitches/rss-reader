package models

import "testing"

func TestFeed_Structure(t *testing.T) {
	feed := Feed{
		ID:          1,
		Title:       "Test Feed",
		URL:         "https://example.com/feed.xml",
		LastFetched: nil,
		Active:      true,
	}

	if feed.Title != "Test Feed" {
		t.Errorf("Expected 'Test Feed', got '%s'", feed.Title)
	}

	if !feed.Active {
		t.Error("Expected Active to be true")
	}
}
