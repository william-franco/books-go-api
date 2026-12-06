package dto

// CreatePurchaseRequest is POST /purchases.
type CreatePurchaseRequest struct {
	BookID int64 `json:"book_id" example:"1"`
}

// PurchaseResponse is a purchase record.
type PurchaseResponse struct {
	ID          int64  `json:"id"`
	BookID      int64  `json:"book_id"`
	PriceCents  int64  `json:"price_cents"`
	PurchasedAt string `json:"purchased_at"`
}

// PurchaseListResponse wraps purchases.
type PurchaseListResponse struct {
	Items  []PurchaseResponse `json:"items"`
	Limit  int                `json:"limit"`
	Offset int                `json:"offset"`
}