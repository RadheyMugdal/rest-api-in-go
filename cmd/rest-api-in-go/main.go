package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/radheymugdal/rest-api-in-go/internal/config"
)

func main() {
	fmt.Println("Welcome to students api")
	// load config
	cfg := config.MustLoad()

	// database setup

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to students api"))
	})
	// setup server
	server := http.Server{
		Addr:    cfg.HttpServer.Address,
		Handler: router,
	}
	slog.Info("Server started", "address", cfg.HttpServer.Address)
	done := make(chan os.Signal, 1)                                    // buffered channel
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM) // it notifies when any signal come from os like close or others
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Failed to start server")
		}
	}()
	<-done
	slog.Info("Shutting down the server")
	// server.Shutdown()   this can also be done
	// this will take time because it may wait for all processes to shutdown
	// it could also posssible it will wait infinitely

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}
}
