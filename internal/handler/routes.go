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
	authSvc := service.NewAuthService(st)
	booksSvc := service.NewBooksService(st)
	healthH := &HealthHandler{}
	authH := NewAuthHandler(authSvc)
	booksH := NewBooksHandler(booksSvc)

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
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)

		r.Get("/books", booksH.List)
		r.Get("/books/{id}", booksH.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireJWT())
			r.Post("/books", booksH.Create)
		})
	})

	return r
}