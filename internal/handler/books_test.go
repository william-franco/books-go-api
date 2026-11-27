package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/integration/viacep"
	"github.com/william-franco/books-go-api/internal/service"
	"github.com/william-franco/books-go-api/internal/store"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*viacep.Address, error) {
	return &viacep.Address{CEP: "01310100", Street: "Rua", Neighborhood: "B", City: "SP", State: "SP"}, nil
}

func TestBooks_AdminCreateClientPurchase(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	r := NewRouter(st)

	adminSvc := service.NewAdminAuthService(st)
	adm, _ := adminSvc.Login(context.Background(), dto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})

	body, _ := json.Marshal(dto.CreateBookRequest{Title: "Book", Author: "Author", PriceCents: 1000})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/books", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create book %d", rec.Code)
	}

	clientSvc := service.NewClientAuthService(st, mockCEP{})
	cli, _ := clientSvc.Register(context.Background(), dto.ClientRegisterRequest{
		Name: "C", Email: "c@test.com", Password: "secret12", Phone: "11", CEP: "01310100", Number: "1",
	})

	pBody, _ := json.Marshal(dto.CreatePurchaseRequest{BookID: 1})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(pBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cli.Token)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("purchase %d %s", rec.Code, rec.Body.String())
	}
}