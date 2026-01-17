package database

import (
	"testing"
)

func TestCreateTables(t *testing.T) {
	db, err := Setup(":memory:")
	if err != nil {
		t.Fatalf("Failed to setup database: %v", err)
	}
	defer db.Close()

	err = RunMigrations(db)
	if err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	// Test that we can insert a feed
	result, err := db.Exec("INSERT INTO feeds (title, url, active) VALUES (?, ?, ?)",
		"Test Feed", "https://example.com/feed.xml", true)
	if err != nil {
		t.Fatalf("Failed to insert feed: %v", err)
	}

	id, _ := result.LastInsertId()
	if id == 0 {
		t.Error("Expected non-zero feed ID")
	}
}
