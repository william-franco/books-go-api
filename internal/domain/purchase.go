package domain

import "time"

// Purchase records a book sale.
type Purchase struct {
	ID          int64
	ClientID    int64
	BookID      int64
	PriceCents  int64
	PurchasedAt time.Time
}