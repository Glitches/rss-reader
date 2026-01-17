package rss

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/mmcdole/gofeed"
	"rss-reader/internal/config"
	"rss-reader/internal/models"
)

type Service struct {
	db     *sql.DB
	parser *gofeed.Parser
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db:     db,
		parser: gofeed.NewParser(),
	}
}

func (s *Service) FetchFeedWithContext(ctx context.Context, url string) (*models.Feed, []*models.Item, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	parser := gofeed.NewParser()
	parser.Client = client

	feed, err := parser.ParseURLWithContext(url, ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch feed %s: %w", url, err)
	}

	// Convert to models
	modelFeed := &models.Feed{
		Title:  feed.Title,
		URL:    url,
		Active: true,
	}

	var items []*models.Item
	for _, item := range feed.Items {
		pubDate := time.Now()
		if item.PublishedParsed != nil {
			pubDate = *item.PublishedParsed
		}

		modelItem := &models.Item{
			Title:       item.Title,
			Link:        item.Link,
			Description: item.Description,
			PubDate:     pubDate,
			GUID:        item.GUID,
			Read:        false,
		}
		items = append(items, modelItem)
	}

	return modelFeed, items, nil
}

func (s *Service) FetchFeed(url string) (*models.Feed, []*models.Item, error) {
	return s.FetchFeedWithContext(context.Background(), url)
}

func (s *Service) RefreshAllFeeds(ctx context.Context, configs []config.FeedConfig) error {
	type result struct {
		feed config.FeedConfig
		err  error
	}

	results := make(chan result, len(configs))

	// Limit concurrency
	semaphore := make(chan struct{}, 5)

	for _, feedConfig := range configs {
		go func(fc config.FeedConfig) {
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			_, _, err := s.FetchFeedWithContext(ctx, fc.URL)
			results <- result{feed: fc, err: err}
		}(feedConfig)
	}

	// Collect results
	for i := 0; i < len(configs); i++ {
		res := <-results
		if res.err != nil {
			log.Printf("Failed to refresh %s: %v", res.feed.Title, res.err)
		}
	}

	return nil
}

func (s *Service) SaveFeed(feed *models.Feed) error {
	query := `INSERT INTO feeds (title, url, active, last_fetched) VALUES (?, ?, ?, ?)
              ON CONFLICT(url) DO UPDATE SET title = excluded.title, active = excluded.active, last_fetched = excluded.last_fetched`
	now := time.Now()
	_, err := s.db.Exec(query, feed.Title, feed.URL, feed.Active, &now)
	return err
}

func (s *Service) SaveItems(items []*models.Item, feedID int) error {
	query := `INSERT OR IGNORE INTO items (feed_id, title, link, description, pub_date, guid, read) VALUES (?, ?, ?, ?, ?, ?, ?)`

	for _, item := range items {
		_, err := s.db.Exec(query, feedID, item.Title, item.Link, item.Description, item.PubDate, item.GUID, item.Read)
		if err != nil {
			log.Printf("Failed to save item %s: %v", item.Title, err)
		}
	}

	return nil
}

func (s *Service) GetFeedID(url string) (int, error) {
	var id int
	err := s.db.QueryRow("SELECT id FROM feeds WHERE url = ?", url).Scan(&id)
	return id, err
}

func (s *Service) GetRecentItems(limit int) ([]*models.Item, error) {
	query := `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
              FROM items i
              JOIN feeds f ON i.feed_id = f.id
              ORDER BY i.pub_date DESC LIMIT ?`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.FeedID, &item.FeedTitle, &item.Title, &item.Link,
			&item.Description, &item.PubDate, &item.GUID, &item.Read)
		if err != nil {
			log.Printf("Failed to scan item: %v", err)
			continue
		}
		items = append(items, &item)
	}

	return items, nil
}

func (s *Service) MarkItemAsRead(itemID int) error {
	query := `UPDATE items SET read = 1 WHERE id = ?`
	_, err := s.db.Exec(query, itemID)
	return err
}

func (s *Service) ImportOPMLFeeds(path string) (int, error) {
	feeds, err := ImportOPML(path)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, feed := range feeds {
		_, err := s.db.Exec(`INSERT OR IGNORE INTO feeds (title, url, active) VALUES (?, ?, 1)`,
			feed.Title, feed.URL)
		if err == nil {
			count++
		}
	}

	return count, nil
}

func (s *Service) GetAllFeeds() ([]struct {
	title string
	url   string
}, error) {
	rows, err := s.db.Query(`SELECT title, url FROM feeds WHERE active = 1 ORDER BY title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []struct {
		title string
		url   string
	}
	for rows.Next() {
		var feed struct {
			title string
			url   string
		}
		if err := rows.Scan(&feed.title, &feed.url); err != nil {
			continue
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

func (s *Service) ExportOPML(path string) error {
	feeds, err := s.GetAllFeeds()
	if err != nil {
		return err
	}
	return ExportOPML(path, feeds)
}
