package router

import (
	"net-http/src/controller"

	"github.com/go-chi/chi/v5"
)

func User() chi.Router {
	r := chi.NewRouter()
	r.Get("/", controller.ReadUsers)
	r.Get("/{id}", controller.ReadUser)
	r.Post("/", controller.CreateUser)
	r.Get("/profile", controller.ReadUserProfile)
	return r
}
