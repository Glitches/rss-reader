package rss

import (
	"testing"
)

func TestSearchItems(t *testing.T) {
	t.Skip("Requires database setup with test data")
}

func TestSearchItemsWithOffset(t *testing.T) {
	t.Skip("Requires database setup with test data")
}

func TestGetSearchResultsCount(t *testing.T) {
	t.Skip("Requires database setup with test data")
}

func TestGetFilteredItems(t *testing.T) {
	t.Skip("Requires database setup with test data")
}

func TestHighlightMatch(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		query    string
		expected string
	}{
		{
			name:     "match at start",
			text:     "Hello World",
			query:    "Hello",
			expected: "\x1b[7mHello\x1b[0m World",
		},
		{
			name:     "match at end",
			text:     "Hello World",
			query:    "World",
			expected: "Hello \x1b[7mWorld\x1b[0m",
		},
		{
			name:     "match in middle",
			text:     "The quick brown fox",
			query:    "quick",
			expected: "The \x1b[7mquick\x1b[0m brown fox",
		},
		{
			name:     "no match",
			text:     "Hello World",
			query:    "test",
			expected: "Hello World",
		},
		{
			name:     "case insensitive",
			text:     "Hello World",
			query:    "hello",
			expected: "\x1b[7mHello\x1b[0m World",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HighlightMatch(tt.text, tt.query)
			if result != tt.expected {
				t.Errorf("HighlightMatch(%q, %q) = %q, want %q", tt.text, tt.query, result, tt.expected)
			}
		})
	}
}

func TestGetAllFeedsDetailed(t *testing.T) {
	t.Skip("Requires database setup with test data")
}
