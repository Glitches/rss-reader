package database

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDatabaseInitialization(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Verify database connectivity
	if err := db.Ping(); err != nil {
		t.Fatalf("Database ping failed: %v", err)
	}

	// Test Feed model insertion and retrieval
	feed := struct {
		Title string
		URL   string
	}{
		Title: "Test Feed",
		URL:   "https://example.com/feed.xml",
	}

	result, err := db.Exec("INSERT INTO feeds (title, url, active) VALUES (?, ?, ?)",
		feed.Title, feed.URL, 1)
	if err != nil {
		t.Fatalf("Failed to insert feed: %v", err)
	}

	feedID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("Failed to get feed ID: %v", err)
	}

	// Test Item model insertion and retrieval
	item := struct {
		FeedID      int
		Title       string
		Link        string
		Description string
		PubDate     time.Time
		GUID        string
	}{
		FeedID:      int(feedID),
		Title:       "Test Item",
		Link:        "https://example.com/item1",
		Description: "Test content",
		PubDate:     time.Now().Truncate(time.Second),
		GUID:        "unique-guid-123",
	}

	result, err = db.Exec("INSERT INTO items (feed_id, title, link, description, pub_date, guid) VALUES (?, ?, ?, ?, ?, ?)",
		item.FeedID, item.Title, item.Link, item.Description, item.PubDate, item.GUID)
	if err != nil {
		t.Fatalf("Failed to insert item: %v", err)
	}

	// Verify data can be queried
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM feeds").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query feeds: %v", err)
	}
	if count != 1 {
		t.Fatalf("Expected 1 feed, got %d", count)
	}

	err = db.QueryRow("SELECT COUNT(*) FROM items").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query items: %v", err)
	}
	if count != 1 {
		t.Fatalf("Expected 1 item, got %d", count)
	}

	// Verify feed data integrity
	var retrievedTitle, retrievedURL string
	err = db.QueryRow("SELECT title, url FROM feeds WHERE id = ?", feedID).
		Scan(&retrievedTitle, &retrievedURL)
	if err != nil {
		t.Fatalf("Failed to retrieve feed: %v", err)
	}

	if retrievedTitle != feed.Title {
		t.Errorf("Expected feed title %q, got %q", feed.Title, retrievedTitle)
	}
	if retrievedURL != feed.URL {
		t.Errorf("Expected feed URL %q, got %q", feed.URL, retrievedURL)
	}

	// Verify item data integrity
	var retrievedItemTitle, retrievedItemLink, retrievedDesc, retrievedItemGUID string
	var retrievedPubDate time.Time
	err = db.QueryRow("SELECT title, link, description, pub_date, guid FROM items WHERE feed_id = ?",
		item.FeedID).Scan(&retrievedItemTitle, &retrievedItemLink, &retrievedDesc, &retrievedPubDate, &retrievedItemGUID)
	if err != nil {
		t.Fatalf("Failed to retrieve item: %v", err)
	}

	if retrievedItemTitle != item.Title {
		t.Errorf("Expected item title %q, got %q", item.Title, retrievedItemTitle)
	}
	if retrievedItemLink != item.Link {
		t.Errorf("Expected item link %q, got %q", item.Link, retrievedItemLink)
	}
	if retrievedDesc != item.Description {
		t.Errorf("Expected item description %q, got %q", item.Description, retrievedDesc)
	}
	if retrievedItemGUID != item.GUID {
		t.Errorf("Expected item GUID %q, got %q", item.GUID, retrievedItemGUID)
	}

	// Test foreign key constraint - try to insert item with non-existent feed ID
	_, err = db.Exec("INSERT INTO items (feed_id, title, link, description, pub_date, guid) VALUES (?, ?, ?, ?, ?, ?)",
		999, "Invalid Item", "https://example.com/invalid", "Invalid content", time.Now(), "invalid-guid")
	if err == nil {
		t.Errorf("Expected foreign key constraint error when inserting item with invalid feed_id")
	}

	// Test unique constraint on feeds URL - try to insert duplicate URL
	_, err = db.Exec("INSERT INTO feeds (title, url, active) VALUES (?, ?, ?)",
		"Another Feed", feed.URL, 1)
	if err == nil {
		t.Errorf("Expected unique constraint error when inserting duplicate feed URL")
	}
}

func TestDatabaseSchemaCreation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "schema_test.db")

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Verify tables exist by querying sqlite_master
	var tables []struct {
		Name string
		Type string
	}

	rows, err := db.Query("SELECT name, type FROM sqlite_master WHERE type IN ('table', 'index')")
	if err != nil {
		t.Fatalf("Failed to query sqlite_master: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var name, dbType string
		if err := rows.Scan(&name, &dbType); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		tables = append(tables, struct {
			Name string
			Type string
		}{name, dbType})
	}

	// Check that required tables exist
	tableNames := make(map[string]bool)
	for _, table := range tables {
		if table.Type == "table" {
			tableNames[table.Name] = true
		}
	}

	if !tableNames["feeds"] {
		t.Error("feeds table not found")
	}
	if !tableNames["items"] {
		t.Error("items table not found")
	}

	// Check that required indexes exist
	indexNames := make(map[string]bool)
	for _, table := range tables {
		if table.Type == "index" {
			indexNames[table.Name] = true
		}
	}

	if !indexNames["idx_items_feed_read"] {
		t.Error("idx_items_feed_read index not found")
	}
	if !indexNames["idx_items_pub_date"] {
		t.Error("idx_items_pub_date index not found")
	}
}

func TestDatabaseFileCreation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "file_test.db")

	// Ensure database file doesn't exist initially
	if _, err := os.Stat(dbPath); err == nil {
		t.Fatalf("Database file should not exist before creating DB")
	}

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Verify database file was created
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("Database file was not created: %v", err)
	}

	// Verify file is not empty
	fileInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("Failed to stat database file: %v", err)
	}

	if fileInfo.Size() == 0 {
		t.Error("Database file is empty")
	}
}
