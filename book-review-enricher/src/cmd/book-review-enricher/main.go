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

	"book-review-enricher/internal/config"
	"book-review-enricher/internal/consumer"
	"book-review-enricher/internal/enrichment"
	"book-review-enricher/internal/health"
	"book-review-enricher/internal/openlibrary"
	"book-review-enricher/internal/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("book-review-enricher stopped", "error", err)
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
	enricher := enrichment.New(store, books, cfg.BookCacheTTL, logger)
	tasks := consumer.New(cfg.Consumer, enricher, logger)

	// Only for the container health check: the port is not published.
	server := &http.Server{
		Addr:              cfg.HealthAddr,
		Handler:           health.Handler(store, tasks, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var consumerDone sync.WaitGroup
	consumerDone.Go(func() { tasks.Run(ctx) })

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("book-review-enricher started", "health_addr", cfg.HealthAddr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		stop()
		consumerDone.Wait()
		return err
	case <-ctx.Done():
	}

	// The consumer finishes the tasks in progress; unfinished ones go back to the queue.
	logger.Info("shutting down")
	consumerDone.Wait()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
