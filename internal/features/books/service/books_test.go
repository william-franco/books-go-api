package service

import (
	"context"
	"testing"

	"github.com/william-franco/books-go-api/internal/common/database"
	booksdto "github.com/william-franco/books-go-api/internal/features/books/dto"
	booksrepo "github.com/william-franco/books-go-api/internal/features/books/repository"
)

func TestBooks_CreateWithPrice(t *testing.T) {
	db, _ := database.Open(":memory:")
	defer db.Close()
	repo := booksrepo.New(db)
	svc := NewBooksService(repo)
	resp, err := svc.Create(context.Background(), 1, booksdto.CreateBookRequest{Title: "T", Author: "A", PriceCents: 500})
	if err != nil || resp.PriceCents != 500 {
		t.Fatalf("err=%v price=%d", err, resp.PriceCents)
	}
}