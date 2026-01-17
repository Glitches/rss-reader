package database

import (
	"database/sql"
	"log"
)

func RunMigrations(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS feeds (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            url TEXT NOT NULL UNIQUE,
            last_fetched DATETIME,
            active BOOLEAN DEFAULT 1
        )`,
		`CREATE TABLE IF NOT EXISTS items (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            feed_id INTEGER NOT NULL,
            title TEXT NOT NULL,
            link TEXT,
            description TEXT,
            pub_date DATETIME,
            guid TEXT NOT NULL,
            read BOOLEAN DEFAULT 0,
            FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE,
            UNIQUE(feed_id, guid)
        )`,
		`CREATE INDEX IF NOT EXISTS idx_items_pub_date ON items(pub_date DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_items_feed_read ON items(feed_id, read)`,
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			return err
		}
	}

	log.Println("Database migrations completed successfully")
	return nil
}
