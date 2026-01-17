package database

import "time"

type Feed struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	URL         string    `json:"url" db:"url"`
	LastFetched time.Time `json:"last_fetched" db:"last_fetched"`
}

type Item struct {
	ID      int       `json:"id" db:"id"`
	FeedID  int       `json:"feed_id" db:"feed_id"`
	Title   string    `json:"title" db:"title"`
	Link    string    `json:"link" db:"link"`
	Content string    `json:"content" db:"content"`
	PubDate time.Time `json:"pub_date" db:"pub_date"`
	GUID    string    `json:"guid" db:"guid"`
}
