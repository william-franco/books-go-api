package service

import (
	"context"
	"testing"

	"github.com/william-franco/books-go-api/internal/common/database"
	booksdto "github.com/william-franco/books-go-api/internal/features/books/dto"
	booksrepo "github.com/william-franco/books-go-api/internal/features/books/repository"
	booksservice "github.com/william-franco/books-go-api/internal/features/books/service"
	purchasesdto "github.com/william-franco/books-go-api/internal/features/purchases/dto"
	purchasesrepo "github.com/william-franco/books-go-api/internal/features/purchases/repository"
)

func TestPurchases_SnapshotPrice(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, _ := database.Open(":memory:")
	defer db.Close()
	ctx := context.Background()
	booksRepository := booksrepo.New(db)
	bs := booksservice.NewBooksService(booksRepository)
	created, _ := bs.Create(ctx, 1, booksdto.CreateBookRequest{Title: "B", Author: "A", PriceCents: 999})
	ps := NewPurchasesService(purchasesrepo.New(db), booksRepository)
	p, err := ps.Create(ctx, 1, purchasesdto.CreatePurchaseRequest{BookID: created.ID})
	if err != nil || p.PriceCents != 999 {
		t.Fatalf("err=%v", err)
	}
}