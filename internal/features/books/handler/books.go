package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/books-go-api/internal/common/database"
	"github.com/william-franco/books-go-api/internal/common/httputil"
	appmiddleware "github.com/william-franco/books-go-api/internal/common/middleware"
	authservice "github.com/william-franco/books-go-api/internal/features/auth/service"
	"github.com/william-franco/books-go-api/internal/features/books/dto"
	booksservice "github.com/william-franco/books-go-api/internal/features/books/service"
)

// BooksHandler serves book endpoints.
type BooksHandler struct {
	svc *booksservice.BooksService
}

// NewBooksHandler returns BooksHandler.
func NewBooksHandler(svc *booksservice.BooksService) *BooksHandler {
	return &BooksHandler{svc: svc}
}

// List handles GET /api/v1/books.
//
// @Summary      List books
// @Description  Public catalog listing
// @Tags         books
// @Produce      json
// @Param        limit   query  int  false  "Limit"   default(20)
// @Param        offset  query  int  false  "Offset"  default(0)
// @Success      200  {object}  dto.BookListResponse
// @Router       /books [get]
func (h *BooksHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// GetByID handles GET /api/v1/books/{id}.
//
// @Summary      Get book by ID
// @Tags         books
// @Produce      json
// @Param        id   path  int  true  "Book ID"
// @Success      200  {object}  dto.BookResponse
// @Failure      404  {object}  httputil.ErrorResponse
// @Router       /books/{id} [get]
func (h *BooksHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "book not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Create handles POST /api/v1/books.
//
// @Summary      Create book
// @Description  Requires JWT bearer token
// @Tags         books
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body  dto.CreateBookRequest  true  "Book"
// @Success      201   {object}  dto.BookResponse
// @Failure      400   {object}  httputil.ErrorResponse
// @Failure      401   {object}  httputil.ErrorResponse
// @Router       /books [post]
func (h *BooksHandler) Create(w http.ResponseWriter, r *http.Request) {
	adminID, ok := appmiddleware.AdminIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), adminID, req)
	if err != nil {
		if errors.Is(err, authservice.ErrInvalidInput) {
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

// Update handles PUT /api/v1/books/{id}.
//
// @Summary      Update book
// @Tags         books
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path  int  true  "Book ID"
// @Param        body  body  dto.UpdateBookRequest  true  "Book"
// @Success      200   {object}  dto.BookResponse
// @Router       /books/{id} [put]
func (h *BooksHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "book not found")
			return
		}
		if errors.Is(err, authservice.ErrInvalidInput) {
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Delete handles DELETE /api/v1/books/{id}.
//
// @Summary      Delete book
// @Tags         books
// @Security     BearerAuth
// @Param        id  path  int  true  "Book ID"
// @Success      204
// @Router       /books/{id} [delete]
func (h *BooksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "book not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}