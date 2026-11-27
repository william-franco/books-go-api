package service

import (
	"context"
	"testing"
	"time"

	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/store"
)

func TestBooksService_CreateListGet(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	fixed := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	ctx := context.Background()
	user, err := st.CreateUser(ctx, "Ana", "a@test.com", "hash", fixed)
	if err != nil {
		t.Fatal(err)
	}

	svc := NewBooksService(st)
	svc.now = func() time.Time { return fixed }
	year := 1899
	created, err := svc.Create(ctx, user.ID, dto.CreateBookRequest{
		Title: "Dom Casmurro", Author: "Machado", PublicationYear: &year,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != "Dom Casmurro" {
		t.Fatalf("title %q", created.Title)
	}

	list, err := svc.List(ctx, 10, 0)
	if err != nil || len(list.Items) != 1 {
		t.Fatalf("list: %v items %d", err, len(list.Items))
	}

	got, err := svc.GetByID(ctx, created.ID)
	if err != nil || got.Author != "Machado" {
		t.Fatalf("get: %v", err)
	}
}

func TestBooksService_InvalidTitle(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewBooksService(st)
	_, err = svc.Create(context.Background(), 1, dto.CreateBookRequest{Title: "", Author: "A"})
	if err != ErrInvalidInput {
		t.Fatalf("got %v", err)
	}
}

func TestBooksService_YearBounds(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewBooksService(st)
	bad := -1
	_, err = svc.Create(context.Background(), 1, dto.CreateBookRequest{Title: "T", Author: "A", PublicationYear: &bad})
	if err != ErrInvalidInput {
		t.Fatalf("got %v", err)
	}
}