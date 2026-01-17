package models

import "time"

type Item struct {
	ID          int       `json:"id" db:"id"`
	FeedID      int       `json:"feed_id" db:"feed_id"`
	FeedTitle   string    `json:"feed_title" db:"feed_title"`
	Title       string    `json:"title" db:"title"`
	Link        string    `json:"link" db:"link"`
	Description string    `json:"description" db:"description"`
	PubDate     time.Time `json:"pub_date" db:"pub_date"`
	GUID        string    `json:"guid" db:"guid"`
	Read        bool      `json:"read" db:"read"`
}
