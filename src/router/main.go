package router

import (
	"net-http/src/middleware"

	"github.com/go-chi/chi/v5"
)

func MainRouter() chi.Router {
	r := chi.NewRouter()

	r.Mount("/user", middleware.AuthMiddleware(User()))
	r.Mount("/auth", Auth())

	return r
}
