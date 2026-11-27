package service

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/books-go-api/internal/domain"
	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/store"
)

// PurchaseStore persistence.
type PurchaseStore interface {
	CreatePurchase(ctx context.Context, p *domain.Purchase) (*domain.Purchase, error)
	ListPurchasesByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Purchase, error)
	BookByID(ctx context.Context, id int64) (*domain.Book, error)
}

// PurchasesService handles purchases.
type PurchasesService struct {
	store PurchaseStore
	now   func() time.Time
}

// NewPurchasesService returns PurchasesService.
func NewPurchasesService(st PurchaseStore) *PurchasesService {
	return &PurchasesService{store: st, now: time.Now}
}

func (s *PurchasesService) Create(ctx context.Context, clientID int64, req dto.CreatePurchaseRequest) (*dto.PurchaseResponse, error) {
	if req.BookID <= 0 {
		return nil, ErrInvalidInput
	}
	book, err := s.store.BookByID(ctx, req.BookID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	now := s.now()
	p := &domain.Purchase{
		ClientID: clientID, BookID: book.ID, PriceCents: book.PriceCents, PurchasedAt: now,
	}
	created, err := s.store.CreatePurchase(ctx, p)
	if err != nil {
		return nil, err
	}
	return purchaseToDTO(created), nil
}

func (s *PurchasesService) ListByClient(ctx context.Context, clientID int64, limit, offset int) (*dto.PurchaseListResponse, error) {
	items, err := s.store.ListPurchasesByClient(ctx, clientID, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.PurchaseResponse, 0, len(items))
	for i := range items {
		out = append(out, *purchaseToDTO(&items[i]))
	}
	return &dto.PurchaseListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func purchaseToDTO(p *domain.Purchase) *dto.PurchaseResponse {
	return &dto.PurchaseResponse{
		ID: p.ID, BookID: p.BookID, PriceCents: p.PriceCents,
		PurchasedAt: p.PurchasedAt.UTC().Format(time.RFC3339),
	}
}