package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/books-go-api/internal/store"
)

func TestNewRouter_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "a@b.com")
	t.Setenv("ADMIN_PASSWORD", "pass123456")
	st, _ := store.Open(":memory:")
	defer st.Close()
	r := NewRouter(st)
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}