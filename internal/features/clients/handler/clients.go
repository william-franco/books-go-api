package handler

import (
	"net/http"
	"strconv"

	"github.com/william-franco/books-go-api/internal/common/httputil"
	appmiddleware "github.com/william-franco/books-go-api/internal/common/middleware"
	"github.com/william-franco/books-go-api/internal/features/clients/dto"
	clientsservice "github.com/william-franco/books-go-api/internal/features/clients/service"
	purchasesdto "github.com/william-franco/books-go-api/internal/features/purchases/dto"
	purchasesservice "github.com/william-franco/books-go-api/internal/features/purchases/service"
)

var (
	_ dto.ClientProfileResponse
	_ purchasesdto.PurchaseListResponse
)

// ClientsHandler serves client profile and history.
type ClientsHandler struct {
	clients   *clientsservice.ClientsService
	purchases *purchasesservice.PurchasesService
}

// NewClientsHandler returns ClientsHandler.
func NewClientsHandler(clients *clientsservice.ClientsService, purchases *purchasesservice.PurchasesService) *ClientsHandler {
	return &ClientsHandler{clients: clients, purchases: purchases}
}

// Me handles GET /api/v1/clients/me.
//
// @Summary      Client profile
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.ClientProfileResponse
// @Router       /clients/me [get]
func (h *ClientsHandler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.clients.Me(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// MyPurchases handles GET /api/v1/clients/me/purchases.
//
// @Summary      Purchase history
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  purchasesdto.PurchaseListResponse
// @Router       /clients/me/purchases [get]
func (h *ClientsHandler) MyPurchases(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.purchases.ListByClient(r.Context(), id, limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}