package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/books-go-api/internal/store"
)

func memRouter(t *testing.T) http.Handler {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRouter(st)
}

func TestNewRouter_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	r := memRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("swagger status = %d, want 200", rec.Code)
	}
}

func TestNewRouter_Swagger_Production_NotExposed(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	r := memRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("swagger status = %d, want 404", rec.Code)
	}
}