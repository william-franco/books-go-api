package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/books-go-api/internal/common/database"
	authservice "github.com/william-franco/books-go-api/internal/features/auth/service"
	booksdto "github.com/william-franco/books-go-api/internal/features/books/dto"
	booksmodel "github.com/william-franco/books-go-api/internal/features/books/model"
)

// BookStore is persistence for books.
type BookStore interface {
	CreateBook(ctx context.Context, b *booksmodel.Book) (*booksmodel.Book, error)
	UpdateBook(ctx context.Context, b *booksmodel.Book) (*booksmodel.Book, error)
	DeleteBook(ctx context.Context, id int64) error
	ListBooks(ctx context.Context, limit, offset int) ([]booksmodel.Book, error)
	BookByID(ctx context.Context, id int64) (*booksmodel.Book, error)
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

func (s *BooksService) Create(ctx context.Context, adminID int64, req booksdto.CreateBookRequest) (*booksdto.BookResponse, error) {
	b, err := s.buildBook(req.Title, req.Author, req.Edition, req.PublicationYear, req.Publisher, req.PriceCents)
	if err != nil {
		return nil, err
	}
	now := s.now()
	b.CreatedByAdminID = adminID
	b.CreatedAt = now
	b.UpdatedAt = now
	created, err := s.books.CreateBook(ctx, b)
	if err != nil {
		return nil, err
	}
	resp := bookToDTO(created)
	return &resp, nil
}

func (s *BooksService) Update(ctx context.Context, id int64, req booksdto.UpdateBookRequest) (*booksdto.BookResponse, error) {
	existing, err := s.books.BookByID(ctx, id)
	if err != nil {
		return nil, err
	}
	b, err := s.buildBook(req.Title, req.Author, req.Edition, req.PublicationYear, req.Publisher, req.PriceCents)
	if err != nil {
		return nil, err
	}
	b.ID = id
	b.CreatedByAdminID = existing.CreatedByAdminID
	b.CreatedAt = existing.CreatedAt
	b.UpdatedAt = s.now()
	updated, err := s.books.UpdateBook(ctx, b)
	if err != nil {
		return nil, err
	}
	resp := bookToDTO(updated)
	return &resp, nil
}

func (s *BooksService) Delete(ctx context.Context, id int64) error {
	return s.books.DeleteBook(ctx, id)
}

func (s *BooksService) buildBook(title, author, edition string, year *int, publisher string, price int64) (*booksmodel.Book, error) {
	title = strings.TrimSpace(title)
	author = strings.TrimSpace(author)
	if title == "" || author == "" || price < 0 {
		return nil, authservice.ErrInvalidInput
	}
	if year != nil && (*year < 0 || *year > 3000) {
		return nil, authservice.ErrInvalidInput
	}
	return &booksmodel.Book{
		Title: title, Author: author,
		Edition: strings.TrimSpace(edition), PublicationYear: year,
		Publisher: strings.TrimSpace(publisher), PriceCents: price,
	}, nil
}

func (s *BooksService) List(ctx context.Context, limit, offset int) (*booksdto.BookListResponse, error) {
	items, err := s.books.ListBooks(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]booksdto.BookResponse, 0, len(items))
	for i := range items {
		out = append(out, bookToDTO(&items[i]))
	}
	return &booksdto.BookListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *BooksService) GetByID(ctx context.Context, id int64) (*booksdto.BookResponse, error) {
	b, err := s.books.BookByID(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	resp := bookToDTO(b)
	return &resp, nil
}

func bookToDTO(b *booksmodel.Book) booksdto.BookResponse {
	return booksdto.BookResponse{
		ID: b.ID, Title: b.Title, Author: b.Author,
		Edition: b.Edition, PublicationYear: b.PublicationYear,
		Publisher: b.Publisher, PriceCents: b.PriceCents,
		CreatedByAdminID: b.CreatedByAdminID,
		CreatedAt:        b.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        b.UpdatedAt.UTC().Format(time.RFC3339),
	}
}