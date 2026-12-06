package dto

// CreateBookRequest is the body for POST /books.
type CreateBookRequest struct {
	Title           string `json:"title" example:"Dom Casmurro"`
	Author          string `json:"author" example:"Machado de Assis"`
	Edition         string `json:"edition,omitempty" example:"1st"`
	PublicationYear *int   `json:"publication_year,omitempty" example:"1899"`
	Publisher       string `json:"publisher,omitempty" example:"Garnier"`
	PriceCents      int64  `json:"price_cents" example:"2990"`
}

// UpdateBookRequest is the body for PUT /books/{id}.
type UpdateBookRequest struct {
	Title           string `json:"title"`
	Author          string `json:"author"`
	Edition         string `json:"edition,omitempty"`
	PublicationYear *int   `json:"publication_year,omitempty"`
	Publisher       string `json:"publisher,omitempty"`
	PriceCents      int64  `json:"price_cents"`
}

// BookResponse is a single book in JSON.
type BookResponse struct {
	ID               int64  `json:"id" example:"1"`
	Title            string `json:"title"`
	Author           string `json:"author"`
	Edition          string `json:"edition,omitempty"`
	PublicationYear  *int   `json:"publication_year,omitempty"`
	Publisher        string `json:"publisher,omitempty"`
	PriceCents       int64  `json:"price_cents"`
	CreatedByAdminID int64  `json:"created_by_admin_id"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// BookListResponse wraps a list of books.
type BookListResponse struct {
	Items  []BookResponse `json:"items"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}