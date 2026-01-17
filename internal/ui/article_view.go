package ui

import (
	"fmt"
	"strings"
)

func (m Model) articleView() string {
	if m.CurrentItem == nil {
		return "No article selected"
	}

	item := m.CurrentItem
	s := ""

	// Title
	s += m.styles.title.Render(item.Title) + "\n\n"

	// Metadata
	s += m.styles.normal.Render(fmt.Sprintf("From: Feed | Published: %s", item.PubDate.Format("Jan 2, 2006 15:04"))) + "\n\n"

	// Content
	content := item.Description
	if content == "" {
		content = "No description available."
	}

	// Simple word wrapping and formatting
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			s += m.styles.normal.Render(wrapText(line, 80)) + "\n\n"
		}
	}

	// Footer
	s += m.styles.footer.Render("q: back to list | o: open in browser")

	return s
}

func wrapText(text string, width int) string {
	if len(text) <= width {
		return text
	}

	var result strings.Builder
	for len(text) > width {
		// Find last space before width
		cut := width
		for i := width - 1; i > 0; i-- {
			if text[i] == ' ' {
				cut = i
				break
			}
		}

		result.WriteString(text[:cut] + "\n")
		text = strings.TrimSpace(text[cut:])
	}
	result.WriteString(text)

	return result.String()
}
