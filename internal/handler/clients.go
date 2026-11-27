package handler

import (
	"net/http"
	"strconv"

	appmiddleware "github.com/william-franco/books-go-api/internal/middleware"
	"github.com/william-franco/books-go-api/internal/dto"
	"github.com/william-franco/books-go-api/internal/service"
)

var _ dto.ClientProfileResponse
var _ dto.PurchaseListResponse

// ClientsHandler serves client profile and history.
type ClientsHandler struct {
	clients   *service.ClientsService
	purchases *service.PurchasesService
}

// NewClientsHandler returns ClientsHandler.
func NewClientsHandler(clients *service.ClientsService, purchases *service.PurchasesService) *ClientsHandler {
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
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.clients.Me(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// MyPurchases handles GET /api/v1/clients/me/purchases.
//
// @Summary      Purchase history
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.PurchaseListResponse
// @Router       /clients/me/purchases [get]
func (h *ClientsHandler) MyPurchases(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.purchases.ListByClient(r.Context(), id, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}