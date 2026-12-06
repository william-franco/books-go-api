package service

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/books-go-api/internal/common/database"
	authservice "github.com/william-franco/books-go-api/internal/features/auth/service"
	booksmodel "github.com/william-franco/books-go-api/internal/features/books/model"
	purchasesdto "github.com/william-franco/books-go-api/internal/features/purchases/dto"
	purchasesmodel "github.com/william-franco/books-go-api/internal/features/purchases/model"
)

// PurchaseWriter persists purchases.
type PurchaseWriter interface {
	CreatePurchase(ctx context.Context, p *purchasesmodel.Purchase) (*purchasesmodel.Purchase, error)
	ListPurchasesByClient(ctx context.Context, clientID int64, limit, offset int) ([]purchasesmodel.Purchase, error)
}

// BookReader loads catalog items for checkout.
type BookReader interface {
	BookByID(ctx context.Context, id int64) (*booksmodel.Book, error)
}

// PurchasesService handles purchases.
type PurchasesService struct {
	purchases PurchaseWriter
	books     BookReader
	now       func() time.Time
}

// NewPurchasesService returns PurchasesService.
func NewPurchasesService(purchases PurchaseWriter, books BookReader) *PurchasesService {
	return &PurchasesService{purchases: purchases, books: books, now: time.Now}
}

func (s *PurchasesService) Create(ctx context.Context, clientID int64, req purchasesdto.CreatePurchaseRequest) (*purchasesdto.PurchaseResponse, error) {
	if req.BookID <= 0 {
		return nil, authservice.ErrInvalidInput
	}
	book, err := s.books.BookByID(ctx, req.BookID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	now := s.now()
	p := &purchasesmodel.Purchase{
		ClientID: clientID, BookID: book.ID, PriceCents: book.PriceCents, PurchasedAt: now,
	}
	created, err := s.purchases.CreatePurchase(ctx, p)
	if err != nil {
		return nil, err
	}
	return purchaseToDTO(created), nil
}

func (s *PurchasesService) ListByClient(ctx context.Context, clientID int64, limit, offset int) (*purchasesdto.PurchaseListResponse, error) {
	items, err := s.purchases.ListPurchasesByClient(ctx, clientID, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]purchasesdto.PurchaseResponse, 0, len(items))
	for i := range items {
		out = append(out, *purchaseToDTO(&items[i]))
	}
	return &purchasesdto.PurchaseListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func purchaseToDTO(p *purchasesmodel.Purchase) *purchasesdto.PurchaseResponse {
	return &purchasesdto.PurchaseResponse{
		ID: p.ID, BookID: p.BookID, PriceCents: p.PriceCents,
		PurchasedAt: p.PurchasedAt.UTC().Format(time.RFC3339),
	}
}