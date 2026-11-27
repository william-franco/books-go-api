package service

import (
	"context"
	"testing"
	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/store"
)

func TestBooks_CreateWithPrice(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	svc := NewBooksService(st)
	resp, err := svc.Create(context.Background(), 1, dto.CreateBookRequest{Title: "T", Author: "A", PriceCents: 500})
	if err != nil || resp.PriceCents != 500 {
		t.Fatalf("err=%v price=%d", err, resp.PriceCents)
	}
}

func TestPurchases_SnapshotPrice(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, _ := store.Open(":memory:")
	defer st.Close()
	ctx := context.Background()
	book := dto.CreateBookRequest{Title: "B", Author: "A", PriceCents: 999}
	bs := NewBooksService(st)
	created, _ := bs.Create(ctx, 1, book)
	ps := NewPurchasesService(st)
	p, err := ps.Create(ctx, 1, dto.CreatePurchaseRequest{BookID: created.ID})
	if err != nil || p.PriceCents != 999 {
		t.Fatalf("err=%v", err)
	}
}