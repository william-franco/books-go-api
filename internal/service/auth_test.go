package service

import (
	"context"
	"testing"
	"time"

	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/store"
)

func TestAuthService_RegisterLogin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	svc := NewAuthService(st)
	svc.now = func() time.Time { return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) }
	ctx := context.Background()

	reg, err := svc.Register(ctx, dto.RegisterRequest{Name: "Ana", Email: "ana@test.com", Password: "secret12"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if reg.Token == "" || reg.User.Email != "ana@test.com" {
		t.Fatalf("unexpected register response")
	}

	_, err = svc.Register(ctx, dto.RegisterRequest{Name: "Bob", Email: "ana@test.com", Password: "secret12"})
	if err != store.ErrConflict {
		t.Fatalf("duplicate email: got %v", err)
	}

	login, err := svc.Login(ctx, dto.LoginRequest{Email: "ana@test.com", Password: "secret12"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if login.Token == "" {
		t.Fatal("expected token")
	}

	_, err = svc.Login(ctx, dto.LoginRequest{Email: "ana@test.com", Password: "wrong"})
	if err != ErrInvalidCredentials {
		t.Fatalf("bad password: got %v", err)
	}
}

func TestAuthService_InvalidInput(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewAuthService(st)
	_, err = svc.Register(context.Background(), dto.RegisterRequest{Name: "", Email: "a@b.com", Password: "secret12"})
	if err != ErrInvalidInput {
		t.Fatalf("got %v", err)
	}
}