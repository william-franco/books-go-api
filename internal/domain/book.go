package domain

import "time"

// Book is a catalog entry.
type Book struct {
	ID               int64
	Title            string
	Author           string
	Edition          string
	PublicationYear  *int
	Publisher        string
	CreatedByUserID  int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}