package dto

// CreateBookRequest is the body for POST /books.
type CreateBookRequest struct {
	Title           string `json:"title" example:"Dom Casmurro"`
	Author          string `json:"author" example:"Machado de Assis"`
	Edition         string `json:"edition,omitempty" example:"1st"`
	PublicationYear *int   `json:"publication_year,omitempty" example:"1899"`
	Publisher       string `json:"publisher,omitempty" example:"Garnier"`
}

// BookResponse is a single book in JSON.
type BookResponse struct {
	ID               int64  `json:"id" example:"1"`
	Title            string `json:"title"`
	Author           string `json:"author"`
	Edition          string `json:"edition,omitempty"`
	PublicationYear  *int   `json:"publication_year,omitempty"`
	Publisher        string `json:"publisher,omitempty"`
	CreatedByUserID  int64  `json:"created_by_user_id"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// BookListResponse wraps a list of books.
type BookListResponse struct {
	Items  []BookResponse `json:"items"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// HealthResponse is the JSON body for GET /health.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}