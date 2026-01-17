package models

import "time"

type Feed struct {
	ID          int        `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	URL         string     `json:"url" db:"url"`
	LastFetched *time.Time `json:"last_fetched" db:"last_fetched"`
	Active      bool       `json:"active" db:"active"`
}
