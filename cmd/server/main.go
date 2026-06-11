package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cinecloud/internal/config"
	"cinecloud/internal/database"
	"cinecloud/internal/handlers"
	"cinecloud/internal/services"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	movies := services.NewMovieService()
	theatres := services.NewTheatreService()
	bookings := services.NewBookingService(db, movies, theatres)
	tickets := services.NewTicketService(cfg.TicketStoragePath, cfg.AppBaseURL)
	email := services.NewEmailService(cfg)
	analytics := services.NewAnalyticsService(db)

	app, err := handlers.New(cfg, movies, theatres, bookings, tickets, email, analytics)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("%s listening on http://0.0.0.0:%s", cfg.AppName, cfg.Port)
	log.Printf("QR verification base URL: %s", cfg.AppBaseURL)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case sig := <-signals:
		log.Printf("received %s, shutting down", sig)
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
