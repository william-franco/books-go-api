package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/store"
)

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRouter(st)
}

func registerAndToken(t *testing.T, r http.Handler) string {
	t.Helper()
	body, _ := json.Marshal(dto.RegisterRequest{Name: "Ana", Email: "ana@test.com", Password: "secret12"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status %d", rec.Code)
	}
	var resp dto.AuthResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	return resp.Token
}

func TestBooksHandler_ListPublic(t *testing.T) {
	r := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/books", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestBooksHandler_CreateUnauthorized(t *testing.T) {
	r := testRouter(t)
	body, _ := json.Marshal(dto.CreateBookRequest{Title: "T", Author: "A"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/books", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestBooksHandler_CreateWithToken(t *testing.T) {
	r := testRouter(t)
	token := registerAndToken(t, r)
	body, _ := json.Marshal(dto.CreateBookRequest{Title: "Book", Author: "Author"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/books", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestBooksHandler_Health(t *testing.T) {
	r := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}
