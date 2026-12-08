package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"book-review-api/internal/config"
	"book-review-api/internal/httpapi"
	"book-review-api/internal/openlibrary"
	"book-review-api/internal/relay"
	"book-review-api/internal/service"
	"book-review-api/internal/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("book-review-api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := storage.Open(cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	store := storage.NewStore(db)
	books := openlibrary.NewClient(cfg.OpenLibrary)
	reviews := service.New(store, books, cfg.MaxPendingBooks)
	publisher := relay.NewPublisher(cfg.RabbitMQURL)
	defer publisher.Close()

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouter(reviews, books, store, publisher, logger, cfg.MaxRequestsInProgress),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// Longer than the Open Library timeout, so a 504 can still be written.
		WriteTimeout: cfg.OpenLibrary.Timeout + 5*time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var relayDone sync.WaitGroup
	relayDone.Go(func() {
		relay.New(store, publisher, cfg.Relay.Interval, cfg.Relay.BatchSize, logger).Run(ctx)
	})

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("book-review-api listening", "addr", cfg.HTTPAddr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		stop()
		relayDone.Wait()
		return err
	case <-ctx.Done():
	}

	// The relay stops with ctx; messages it did not publish stay in the outbox for the next start.
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = server.Shutdown(shutdownCtx)
	relayDone.Wait()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
