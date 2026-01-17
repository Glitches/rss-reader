package rss

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOPMLImport(t *testing.T) {
	tmpDir := t.TempDir()
	opmlPath := filepath.Join(tmpDir, "feeds.opml")

	opmlContent := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="1.0">
    <head>
        <title>My Feeds</title>
    </head>
    <body>
        <outline text="Tech News" title="Tech News">
            <outline type="rss" text="Hacker News" title="Hacker News" xmlUrl="https://news.ycombinator.com/rss" htmlUrl="https://news.ycombinator.com"/>
            <outline type="rss" text="TechCrunch" title="TechCrunch" xmlUrl="https://techcrunch.com/feed/" htmlUrl="https://techcrunch.com"/>
        </outline>
        <outline type="rss" text="BBC World" title="BBC World" xmlUrl="http://feeds.bbci.co.uk/news/world/rss.xml" htmlUrl="https://www.bbc.co.uk/news"/>
    </body>
</opml>`

	err := os.WriteFile(opmlPath, []byte(opmlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test OPML file: %v", err)
	}

	feeds, err := ImportOPML(opmlPath)
	if err != nil {
		t.Fatalf("ImportOPML failed: %v", err)
	}

	if len(feeds) != 3 {
		t.Errorf("Expected 3 feeds, got %d", len(feeds))
	}

	expected := []struct {
		title string
		url   string
	}{
		{"Hacker News", "https://news.ycombinator.com/rss"},
		{"TechCrunch", "https://techcrunch.com/feed/"},
		{"BBC World", "http://feeds.bbci.co.uk/news/world/rss.xml"},
	}

	for i, exp := range expected {
		if feeds[i].Title != exp.title {
			t.Errorf("Feed %d: expected title %q, got %q", i, exp.title, feeds[i].Title)
		}
		if feeds[i].URL != exp.url {
			t.Errorf("Feed %d: expected url %q, got %q", i, exp.url, feeds[i].URL)
		}
	}
}

func TestOPMLImportEmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	opmlPath := filepath.Join(tmpDir, "empty.opml")

	opmlContent := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="1.0">
    <head>
        <title>Empty</title>
    </head>
    <body>
    </body>
</opml>`

	err := os.WriteFile(opmlPath, []byte(opmlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test OPML file: %v", err)
	}

	feeds, err := ImportOPML(opmlPath)
	if err != nil {
		t.Fatalf("ImportOPML failed: %v", err)
	}

	if len(feeds) != 0 {
		t.Errorf("Expected 0 feeds, got %d", len(feeds))
	}
}

func TestOPMLImportNestedOutlines(t *testing.T) {
	tmpDir := t.TempDir()
	opmlPath := filepath.Join(tmpDir, "nested.opml")

	opmlContent := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="1.0">
    <head>
        <title>Nested</title>
    </head>
    <body>
        <outline text="Folder" title="Folder">
            <outline text="Subfolder" title="Subfolder">
                <outline type="rss" text="Deep Feed" title="Deep Feed" xmlUrl="https://example.com/feed.xml"/>
            </outline>
        </outline>
    </body>
</opml>`

	err := os.WriteFile(opmlPath, []byte(opmlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test OPML file: %v", err)
	}

	feeds, err := ImportOPML(opmlPath)
	if err != nil {
		t.Fatalf("ImportOPML failed: %v", err)
	}

	if len(feeds) != 1 {
		t.Errorf("Expected 1 feed, got %d", len(feeds))
	}

	if feeds[0].Title != "Deep Feed" {
		t.Errorf("Expected title 'Deep Feed', got %q", feeds[0].Title)
	}
	if feeds[0].URL != "https://example.com/feed.xml" {
		t.Errorf("Expected url 'https://example.com/feed.xml', got %q", feeds[0].URL)
	}
}

func TestOPMLExport(t *testing.T) {
	tmpDir := t.TempDir()
	opmlPath := filepath.Join(tmpDir, "export.opml")

	feeds := []struct {
		title string
		url   string
	}{
		{"Test Feed", "https://example.com/feed1.xml"},
		{"Another Feed", "https://example.com/feed2.xml"},
	}

	err := ExportOPML(opmlPath, feeds)
	if err != nil {
		t.Fatalf("ExportOPML failed: %v", err)
	}

	data, err := os.ReadFile(opmlPath)
	if err != nil {
		t.Fatalf("Failed to read exported OPML: %v", err)
	}

	content := string(data)

	if len(content) == 0 {
		t.Error("Exported OPML is empty")
	}
	if !contains(content, "<?xml version=\"1.0\"") {
		t.Error("Missing XML declaration")
	}
	if !contains(content, "<opml version=\"1.0\">") {
		t.Error("Missing OPML element")
	}
	if !contains(content, "Test Feed") {
		t.Error("Missing first feed title")
	}
	if !contains(content, "https://example.com/feed1.xml") {
		t.Error("Missing first feed URL")
	}
}

func TestOPMLExportEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	opmlPath := filepath.Join(tmpDir, "empty_export.opml")

	err := ExportOPML(opmlPath, []struct {
		title string
		url   string
	}{})
	if err != nil {
		t.Fatalf("ExportOPML failed: %v", err)
	}

	data, err := os.ReadFile(opmlPath)
	if err != nil {
		t.Fatalf("Failed to read exported OPML: %v", err)
	}

	content := string(data)

	if !contains(content, "<opml version=\"1.0\">") {
		t.Error("Missing OPML element for empty export")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
