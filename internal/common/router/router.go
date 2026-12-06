package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/books-go-api/internal/common/config"
	"github.com/william-franco/books-go-api/internal/common/database"
	appmiddleware "github.com/william-franco/books-go-api/internal/common/middleware"
	addresshandler "github.com/william-franco/books-go-api/internal/features/address/handler"
	authhandler "github.com/william-franco/books-go-api/internal/features/auth/handler"
	authrepo "github.com/william-franco/books-go-api/internal/features/auth/repository"
	authservice "github.com/william-franco/books-go-api/internal/features/auth/service"
	bookshandler "github.com/william-franco/books-go-api/internal/features/books/handler"
	booksrepo "github.com/william-franco/books-go-api/internal/features/books/repository"
	booksservice "github.com/william-franco/books-go-api/internal/features/books/service"
	clientshandler "github.com/william-franco/books-go-api/internal/features/clients/handler"
	clientsservice "github.com/william-franco/books-go-api/internal/features/clients/service"
	healthhandler "github.com/william-franco/books-go-api/internal/features/health/handler"
	purchaseshandler "github.com/william-franco/books-go-api/internal/features/purchases/handler"
	purchasesrepo "github.com/william-franco/books-go-api/internal/features/purchases/repository"
	purchasesservice "github.com/william-franco/books-go-api/internal/features/purchases/service"

	_ "github.com/william-franco/books-go-api/docs"
)

// New builds the HTTP router.
func New(db *database.DB) http.Handler {
	authRepository := authrepo.New(db)
	booksRepository := booksrepo.New(db)
	purchasesRepository := purchasesrepo.New(db)

	adminAuth := authservice.NewAdminAuthService(authRepository)
	clientAuth := authservice.NewClientAuthService(authRepository, nil)
	booksSvc := booksservice.NewBooksService(booksRepository)
	purchasesSvc := purchasesservice.NewPurchasesService(purchasesRepository, booksRepository)
	clientsSvc := clientsservice.NewClientsService(authRepository)

	healthH := &healthhandler.HealthHandler{}
	adminAuthH := authhandler.NewAdminAuthHandler(adminAuth)
	clientAuthH := authhandler.NewClientAuthHandler(clientAuth)
	addressH := addresshandler.NewAddressHandler()
	booksH := bookshandler.NewBooksHandler(booksSvc)
	purchasesH := purchaseshandler.NewPurchasesHandler(purchasesSvc)
	clientsH := clientshandler.NewClientsHandler(clientsSvc, purchasesSvc)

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