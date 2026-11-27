package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/books-go-api/internal/config"
	appmiddleware "github.com/william-franco/books-go-api/internal/middleware"
	"github.com/william-franco/books-go-api/internal/service"
	"github.com/william-franco/books-go-api/internal/store"

	_ "github.com/william-franco/books-go-api/docs"
)

// NewRouter builds the HTTP router.
func NewRouter(st *store.Store) http.Handler {
	adminAuth := service.NewAdminAuthService(st)
	clientAuth := service.NewClientAuthService(st, nil)
	booksSvc := service.NewBooksService(st)
	purchasesSvc := service.NewPurchasesService(st)
	clientsSvc := service.NewClientsService(st)

	healthH := &HealthHandler{}
	adminAuthH := NewAdminAuthHandler(adminAuth)
	clientAuthH := NewClientAuthHandler(clientAuth)
	addressH := NewAddressHandler()
	booksH := NewBooksHandler(booksSvc)
	purchasesH := NewPurchasesHandler(purchasesSvc)
	clientsH := NewClientsHandler(clientsSvc, purchasesSvc)

	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", healthH.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/admin/login", adminAuthH.Login)
		r.Post("/auth/client/register", clientAuthH.Register)
		r.Post("/auth/client/login", clientAuthH.Login)

		r.Get("/address/cep/{cep}", addressH.GetByCEP)

		r.Get("/books", booksH.List)
		r.Get("/books/{id}", booksH.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireAdmin())
			r.Post("/books", booksH.Create)
			r.Put("/books/{id}", booksH.Update)
			r.Delete("/books/{id}", booksH.Delete)
		})

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireClient())
			r.Post("/purchases", purchasesH.Create)
			r.Get("/clients/me", clientsH.Me)
			r.Get("/clients/me/purchases", clientsH.MyPurchases)
		})
	})

	return r
}