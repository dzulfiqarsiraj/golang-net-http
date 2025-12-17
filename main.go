package main

import (
	"context"
	"fmt"
	"log"
	"net-http/src/router"
	"net-http/src/utils"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Connect DB
	utils.ConnectDb()
	defer func() {
		if utils.Client != nil {
			_ = utils.Client.Disconnect(context.Background())
		}
	}()

	if err := utils.EnsureIndexes(utils.DB); err != nil {
		log.Fatal(err)
	}

	// Routing system
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/app", router.MainRouter())
	fmt.Println("Server is running on port:8000")
	http.ListenAndServe(":8000", r)
}
