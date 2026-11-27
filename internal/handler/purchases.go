package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	appmiddleware "github.com/william-franco/books-go-api/internal/middleware"
	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/service"
	"github.com/william-franco/books-go-api/internal/store"
)

// PurchasesHandler handles purchases.
type PurchasesHandler struct {
	svc *service.PurchasesService
}

// NewPurchasesHandler returns PurchasesHandler.
func NewPurchasesHandler(svc *service.PurchasesService) *PurchasesHandler {
	return &PurchasesHandler{svc: svc}
}

// Create handles POST /api/v1/purchases.
//
// @Summary      Buy a book
// @Tags         purchases
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body  dto.CreatePurchaseRequest  true  "Purchase"
// @Success      201   {object}  dto.PurchaseResponse
// @Router       /purchases [post]
func (h *PurchasesHandler) Create(w http.ResponseWriter, r *http.Request) {
	clientID, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreatePurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), clientID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "book not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}