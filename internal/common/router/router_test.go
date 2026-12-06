package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/books-go-api/internal/common/database"
	"github.com/william-franco/books-go-api/internal/common/integration/viacep"
	authdto "github.com/william-franco/books-go-api/internal/features/auth/dto"
	authservice "github.com/william-franco/books-go-api/internal/features/auth/service"
	authrepo "github.com/william-franco/books-go-api/internal/features/auth/repository"
	booksdto "github.com/william-franco/books-go-api/internal/features/books/dto"
	purchasesdto "github.com/william-franco/books-go-api/internal/features/purchases/dto"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*viacep.Address, error) {
	return &viacep.Address{CEP: "01310100", Street: "Rua", Neighborhood: "B", City: "SP", State: "SP"}, nil
}

func TestNew_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "a@b.com")
	t.Setenv("ADMIN_PASSWORD", "pass123456")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := New(db)
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestNew_AdminCreateClientPurchase(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := New(db)

	repo := authrepo.New(db)
	adminSvc := authservice.NewAdminAuthService(repo)
	adm, _ := adminSvc.Login(context.Background(), authdto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})

	body, _ := json.Marshal(booksdto.CreateBookRequest{Title: "Book", Author: "Author", PriceCents: 1000})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/books", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create book %d", rec.Code)
	}

	clientSvc := authservice.NewClientAuthService(repo, mockCEP{})
	cli, _ := clientSvc.Register(context.Background(), authdto.ClientRegisterRequest{
		Name: "C", Email: "c@test.com", Password: "secret12", Phone: "11", CEP: "01310100", Number: "1",
	})

	pBody, _ := json.Marshal(purchasesdto.CreatePurchaseRequest{BookID: 1})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(pBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cli.Token)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("purchase %d %s", rec.Code, rec.Body.String())
	}
}