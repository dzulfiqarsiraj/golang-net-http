package router

import (
	"net-http/src/controller"

	"github.com/go-chi/chi/v5"
)

func Auth() chi.Router {
	r := chi.NewRouter()
	r.Post("/register", controller.Register)
	r.Post("/login", controller.Login)
	return r
}
