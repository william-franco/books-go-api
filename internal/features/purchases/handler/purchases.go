package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/william-franco/books-go-api/internal/common/database"
	"github.com/william-franco/books-go-api/internal/common/httputil"
	appmiddleware "github.com/william-franco/books-go-api/internal/common/middleware"
	authservice "github.com/william-franco/books-go-api/internal/features/auth/service"
	"github.com/william-franco/books-go-api/internal/features/purchases/dto"
	purchasesservice "github.com/william-franco/books-go-api/internal/features/purchases/service"
)

// PurchasesHandler handles purchases.
type PurchasesHandler struct {
	svc *purchasesservice.PurchasesService
}

// NewPurchasesHandler returns PurchasesHandler.
func NewPurchasesHandler(svc *purchasesservice.PurchasesService) *PurchasesHandler {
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
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreatePurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), clientID, req)
	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, database.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "book not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}