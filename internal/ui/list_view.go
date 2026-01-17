package ui

import (
	"fmt"
	"github.com/dustin/go-humanize"
	"rss-reader/internal/models"
	"strings"
)

func (m Model) listView() string {
	// Generate content for the viewport
	content := m.generateListContent()

	// Set the content
	m.viewport.SetContent(content)

	// Auto-scroll to keep selected item visible
	m.scrollToSelected()

	// Build the final view with header and footer
	var s string

	if m.searchMode {
		s += m.styles.title.Render("Search: "+m.searchQuery) + "\n"
	} else {
		s += m.styles.title.Render("RSS Reader") + "\n"
	}

	// Add the viewport content
	s += m.viewport.View() + "\n"

	// Add footer
	footer := "j/k: navigate"
	if m.searchMode {
		footer += " | n/N: next/prev | esc: clear"
	} else {
		footer += " | Enter: read"
	}
	footer += " | r: refresh | /: search | i: import | e: export | q: quit"

	count := len(m.Items)
	status := fmt.Sprintf("%d items", count)
	if m.searchMode {
		status = fmt.Sprintf("%d results", count)
	}

	s += m.styles.footer.Render(status + " | " + footer)

	return s
}

func (m Model) generateListContent() string {
	s := ""

	if len(m.Items) == 0 {
		s += "No items available"
		if m.searchMode {
			s += " for search: " + m.searchQuery
		}
		s += ". Press 'r' to refresh feeds.\n"
		return s
	}

	// Group items by feed
	groupedItems := make(map[string][]*models.Item)
	var feedOrder []string

	for _, item := range m.Items {
		feedTitle := item.FeedTitle
		if _, exists := groupedItems[feedTitle]; !exists {
			feedOrder = append(feedOrder, feedTitle)
		}
		groupedItems[feedTitle] = append(groupedItems[feedTitle], item)
	}

	// Track display positions and their corresponding item indices
	displayIndex := 0
	itemIndex := 0

	for _, feedTitle := range feedOrder {
		items := groupedItems[feedTitle]

		// Add feed header (non-selectable)
		feedHeader := fmt.Sprintf("=== %s ===", feedTitle)
		s += m.styles.title.Render(feedHeader) + "\n"
		displayIndex++

		// Add items for this feed (selectable)
		for _, item := range items {
			prefix := "▸"

			readStatus := "•"
			if item.Read {
				readStatus = "○"
			}

			timeAgo := humanize.Time(item.PubDate)

			title := item.Title
			if m.searchMode && m.searchQuery != "" {
				title = highlightText(title, m.searchQuery)
			}

			// Remove feed title from individual item line
			line := fmt.Sprintf("%s [%s] %s - %s",
				prefix, readStatus, title, timeAgo)

			if itemIndex == m.SelectedItem {
				s += m.styles.selected.Render(line) + "\n"
			} else {
				s += m.styles.normal.Render(line) + "\n"
			}
			displayIndex++
			itemIndex++
		}

		// Add spacing between feeds
		s += "\n"
	}

	return s
}

func (m *Model) scrollToSelected() {
	if len(m.Items) == 0 {
		return
	}

	// Count feed headers that appear before the selected item
	feedHeadersSeen := 0

	if len(m.Items) > 0 {
		currentFeed := m.Items[0].FeedTitle
		for i := 0; i < m.SelectedItem; i++ {
			// If we're switching to a new feed, count a header
			if m.Items[i].FeedTitle != currentFeed {
				feedHeadersSeen++
				currentFeed = m.Items[i].FeedTitle
			}
		}
	}

	// Calculate the line position: selected item index + first header + additional headers
	selectedLine := m.SelectedItem + feedHeadersSeen + 1

	// Ensure the selected line is visible in the viewport
	viewportTop := m.viewport.YOffset
	viewportBottom := viewportTop + m.viewport.Height - 1

	if selectedLine < viewportTop {
		// Scroll up to show selected item
		m.viewport.YOffset = selectedLine
	} else if selectedLine > viewportBottom {
		// Scroll down to show selected item
		newOffset := selectedLine - m.viewport.Height + 1
		m.viewport.YOffset = newOffset
	}
}

func highlightText(text, query string) string {
	lowerText := strings.ToLower(text)
	lowerQuery := strings.ToLower(query)

	idx := strings.Index(lowerText, lowerQuery)
	if idx == -1 {
		return text
	}

	return text[:idx] + "\x1b[7m" + text[idx:idx+len(query)] + "\x1b[0m" + text[idx+len(query):]
}
