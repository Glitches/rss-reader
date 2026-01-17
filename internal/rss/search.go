package rss

import (
	"database/sql"
	"strings"

	"rss-reader/internal/models"
)

func (s *Service) SearchItems(query string, limit int) ([]*models.Item, error) {
	searchQuery := `%` + query + `%`
	q := `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
              FROM items i
              JOIN feeds f ON i.feed_id = f.id
              WHERE i.title LIKE ? OR i.description LIKE ?
              ORDER BY i.pub_date DESC LIMIT ?`

	rows, err := s.db.Query(q, searchQuery, searchQuery, limit)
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
			continue
		}
		items = append(items, &item)
	}

	return items, nil
}

func (s *Service) SearchItemsWithOffset(query string, offset, limit int) ([]*models.Item, error) {
	searchQuery := `%` + query + `%`
	q := `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
              FROM items i
              JOIN feeds f ON i.feed_id = f.id
              WHERE i.title LIKE ? OR i.description LIKE ?
              ORDER BY i.pub_date DESC LIMIT ? OFFSET ?`

	rows, err := s.db.Query(q, searchQuery, searchQuery, limit, offset)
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
			continue
		}
		items = append(items, &item)
	}

	return items, nil
}

func (s *Service) GetSearchResultsCount(query string) (int, error) {
	searchQuery := `%` + query + `%`
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM items WHERE title LIKE ? OR description LIKE ?`,
		searchQuery, searchQuery).Scan(&count)
	return count, err
}

func (s *Service) GetFilteredItems(feedID int, onlyUnread bool, limit int) ([]*models.Item, error) {
	var query string
	var args []interface{}

	if feedID > 0 {
		if onlyUnread {
			query = `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
                  FROM items i
                  JOIN feeds f ON i.feed_id = f.id
                  WHERE i.feed_id = ? AND i.read = 0
                  ORDER BY i.pub_date DESC LIMIT ?`
			args = []interface{}{feedID, limit}
		} else {
			query = `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
                  FROM items i
                  JOIN feeds f ON i.feed_id = f.id
                  WHERE i.feed_id = ?
                  ORDER BY i.pub_date DESC LIMIT ?`
			args = []interface{}{feedID, limit}
		}
	} else {
		if onlyUnread {
			query = `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
                  FROM items i
                  JOIN feeds f ON i.feed_id = f.id
                  WHERE i.read = 0
                  ORDER BY i.pub_date DESC LIMIT ?`
			args = []interface{}{limit}
		} else {
			query = `SELECT i.id, i.feed_id, f.title, i.title, i.link, i.description, i.pub_date, i.guid, i.read
                  FROM items i
                  JOIN feeds f ON i.feed_id = f.id
                  ORDER BY i.pub_date DESC LIMIT ?`
			args = []interface{}{limit}
		}
	}

	rows, err := s.db.Query(query, args...)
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
			continue
		}
		items = append(items, &item)
	}

	return items, nil
}

func HighlightMatch(text, query string) string {
	idx := strings.Index(strings.ToLower(text), strings.ToLower(query))
	if idx == -1 {
		return text
	}

	return text[:idx] + "\x1b[7m" + text[idx:idx+len(query)] + "\x1b[0m" + text[idx+len(query):]
}

func (s *Service) GetAllFeedsDetailed() ([]FeedInfo, error) {
	rows, err := s.db.Query(`SELECT id, title, url FROM feeds WHERE active = 1 ORDER BY title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []FeedInfo
	for rows.Next() {
		var feed FeedInfo
		var url sql.NullString
		if err := rows.Scan(&feed.ID, &feed.Title, &url); err != nil {
			continue
		}
		if url.Valid {
			feed.URL = url.String
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

type FeedInfo struct {
	ID    int
	Title string
	URL   string
}
