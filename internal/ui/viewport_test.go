package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	"rss-reader/internal/models"
)

func TestModel_ListViewScrolling(t *testing.T) {
	// Create a model with viewport
	vp := viewport.New(80, 10) // 10 lines height
	model := Model{
		Items:        make([]*models.Item, 20), // 20 items to test scrolling
		SelectedItem: 15,                       // Select an item that should be below initial viewport
		styles:       defaultStyles(),
		viewport:     vp,
	}

	// Set up some test items with different feed titles to simulate grouped items
	now := time.Now()
	for i := 0; i < 20; i++ {
		model.Items[i] = &models.Item{
			ID:        i + 1,
			Title:     "Test Item Title",
			Link:      "http://example.com",
			PubDate:   now,
			Read:      false,
			FeedTitle: "Test Feed",
		}
	}

	// Generate list content
	content := model.generateListContent()
	if content == "" {
		t.Fatal("Expected non-empty content")
	}

	// Set content to viewport
	model.viewport.SetContent(content)

	// Call scrollToSelected to see if it adjusts viewport
	model.scrollToSelected()

	// After scrolling, the selected item should be visible
	// This means YOffset should be adjusted so selected line is within viewport bounds
	viewportBottom := model.viewport.YOffset + model.viewport.Height - 1
	selectedLineEstimate := model.SelectedItem + 1 // +1 for feed header

	if selectedLineEstimate < model.viewport.YOffset {
		t.Errorf("Selected item line %d is above viewport top %d", selectedLineEstimate, model.viewport.YOffset)
	} else if selectedLineEstimate > viewportBottom {
		t.Errorf("Selected item line %d is below viewport bottom %d", selectedLineEstimate, viewportBottom)
	}
}

func TestModel_ListViewGeneration(t *testing.T) {
	now := time.Now()
	model := Model{
		Items: []*models.Item{
			{
				ID:        1,
				Title:     "First Item",
				Link:      "http://example.com/1",
				PubDate:   now,
				Read:      false,
				FeedTitle: "Feed A",
			},
			{
				ID:        2,
				Title:     "Second Item",
				Link:      "http://example.com/2",
				PubDate:   now,
				Read:      true,
				FeedTitle: "Feed B",
			},
		},
		SelectedItem: 1,
		styles:       defaultStyles(),
		viewport:     viewport.New(80, 10),
	}

	content := model.generateListContent()
	if content == "" {
		t.Fatal("Expected non-empty content")
	}

	// Should contain feed headers
	if !contains(content, "=== Feed A ===") {
		t.Error("Expected to find Feed A header")
	}
	if !contains(content, "=== Feed B ===") {
		t.Error("Expected to find Feed B header")
	}

	// Should contain items
	if !contains(content, "First Item") {
		t.Error("Expected to find First Item")
	}
	if !contains(content, "Second Item") {
		t.Error("Expected to find Second Item")
	}

	// Should show selection indicator (▸) for selected item
	if !contains(content, "▸") {
		t.Error("Expected to find selection indicator")
	}

	// Should show read status
	if !contains(content, "•") || !contains(content, "○") {
		t.Error("Expected to find read status indicators")
	}
}

func contains(content, substring string) bool {
	return strings.Contains(content, substring)
}
