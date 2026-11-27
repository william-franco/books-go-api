package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/books-go-api/internal/domain"
	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/store"
)

// BookStore is persistence for books.
type BookStore interface {
	CreateBook(ctx context.Context, b *domain.Book) (*domain.Book, error)
	ListBooks(ctx context.Context, limit, offset int) ([]domain.Book, error)
	BookByID(ctx context.Context, id int64) (*domain.Book, error)
}

// BooksService handles book use cases.
type BooksService struct {
	books BookStore
	now   func() time.Time
}

// NewBooksService returns BooksService.
func NewBooksService(books BookStore) *BooksService {
	return &BooksService{books: books, now: time.Now}
}

func (s *BooksService) Create(ctx context.Context, userID int64, req dto.CreateBookRequest) (*dto.BookResponse, error) {
	title := strings.TrimSpace(req.Title)
	author := strings.TrimSpace(req.Author)
	if title == "" || author == "" {
		return nil, ErrInvalidInput
	}
	if req.PublicationYear != nil && (*req.PublicationYear < 0 || *req.PublicationYear > 3000) {
		return nil, ErrInvalidInput
	}
	now := s.now()
	b := &domain.Book{
		Title: title, Author: author,
		Edition: strings.TrimSpace(req.Edition),
		PublicationYear: req.PublicationYear,
		Publisher:       strings.TrimSpace(req.Publisher),
		CreatedByUserID: userID,
		CreatedAt:       now, UpdatedAt: now,
	}
	created, err := s.books.CreateBook(ctx, b)
	if err != nil {
		return nil, err
	}
	resp := bookToDTO(created)
	return &resp, nil
}

func (s *BooksService) List(ctx context.Context, limit, offset int) (*dto.BookListResponse, error) {
	items, err := s.books.ListBooks(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.BookResponse, 0, len(items))
	for i := range items {
		out = append(out, bookToDTO(&items[i]))
	}
	return &dto.BookListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *BooksService) GetByID(ctx context.Context, id int64) (*dto.BookResponse, error) {
	b, err := s.books.BookByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	resp := bookToDTO(b)
	return &resp, nil
}

func bookToDTO(b *domain.Book) dto.BookResponse {
	return dto.BookResponse{
		ID: b.ID, Title: b.Title, Author: b.Author,
		Edition: b.Edition, PublicationYear: b.PublicationYear,
		Publisher: b.Publisher, CreatedByUserID: b.CreatedByUserID,
		CreatedAt: b.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: b.UpdatedAt.UTC().Format(time.RFC3339),
	}
}