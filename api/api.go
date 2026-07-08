package api

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/miguelkapicius/crud-go/users"
)

func NewHandler(db *sql.DB) http.Handler {
	r := chi.NewMux()
	repo := users.NewRepository(db)

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Post("/users", users.Insert(repo))
	r.Get("/users", users.FindAll(repo))
	r.Get("/users/{id}", users.FindById(repo))
	r.Put("/users/{id}", users.Update(repo))
	r.Delete("/users/{id}", users.Delete(repo))

	return r
}
