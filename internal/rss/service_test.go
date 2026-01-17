package rss

import (
	"github.com/mmcdole/gofeed"
	"testing"
)

func TestParseFeed(t *testing.T) {
	parser := gofeed.NewParser()
	feed, err := parser.ParseString(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
<channel>
<title>Test Feed</title>
<item>
<title>Test Item</title>
<link>https://example.com/item1</link>
<description>Test description</description>
<pubDate>Mon, 01 Jan 2024 12:00:00 GMT</pubDate>
<guid>item1</guid>
</item>
</channel>
</rss>`)

	if err != nil {
		t.Fatalf("Failed to parse feed: %v", err)
	}

	if feed.Title != "Test Feed" {
		t.Errorf("Expected 'Test Feed', got '%s'", feed.Title)
	}

	if len(feed.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(feed.Items))
	}
}
