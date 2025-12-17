package router

import "github.com/go-chi/chi/v5"

func MainRouter() chi.Router {
	r := chi.NewRouter()

	r.Mount("/user", User())

	return r
}
