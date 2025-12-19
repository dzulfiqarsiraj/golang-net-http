package main

import (
	"context"
	"fmt"
	"log"
	"net-http/src/router"
	"net-http/src/utils"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

/*
Flow
1. Koneksi DB dibuka
2. Server disiapkan
3. Server mulai jalan di latar belakang
4. Program menunggu di <-interrupt> -> tidak melakukan apa-apa sampai ada Ctrl-C
5. Kamu pencet Ctrl+C
6. Muncul tulisan: "Shutting down server..."
7. Server berhenti melayani, tunggu request selesai (max 10 detik)
8. Koneksi DB diputuss (max 10 detik)
9. Program berhenti dengan rapi dan aman

note:
os.Interrupt = sinyal dari Ctrl+C
syscall.SIGTERM = sinyal dari sistem (misal: saat kamu docker stop atau Kubernetes matikan pod)
*/

func main() {
	// Connect DB
	utils.ConnectDb()
	closeDB := func() {
		if utils.Client != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = utils.Client.Disconnect(ctx)
		}
	}
	defer closeDB()

	if err := utils.EnsureIndexes(utils.DB); err != nil {
		log.Printf("Failed to ensure indexes: %v", err)
		closeDB()
		log.Fatal(err)
	}

	// Routing system
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/app", router.MainRouter())
	fmt.Println("Server is running on port:8000")
	srv := &http.Server{Addr: ":8000", Handler: r}

	// Jalankan server di goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Tunggu sinyal interrupt (Ctrl+C) atau SIGTERM
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	// Tunggu sampai ada sinyal
	<-interrupt
	fmt.Println("\nShutting down server...")

	// ... (tambahkan sinyal OS untuk shutdown)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
