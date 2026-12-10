package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"hotel.booking.natali/internal/handlers"
	"hotel.booking.natali/internal/repository"
	"hotel.booking.natali/pkg/postgres"
)

func main() {
	var cfg handlers.Config
	flag.IntVar(&cfg.Port, "port", 4000, "API server port")
	flag.StringVar(&cfg.Env, "env", "development", "Environment (development|staging|production)")
	flag.StringVar(&cfg.Db.Dsn, "db-dsn", "postgres://postgres:пароль@localhost:5432/hotel_booking?sslmode=disable", "PostgreSQL DSN")
	flag.IntVar(&cfg.Db.MaxOpenConns, "db-max-open-conns", 25, "PostgreSQL max open connections")
	flag.StringVar(&cfg.Db.MaxIdleTime, "db-max-idle-time", "15m", "PostgreSQL max connection idle time")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	pool, err := postgres.NewPool(cfg.Db, logger)
	if err != nil {
		logger.Error("failed to create PostgreSQL pool", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	app := &handlers.Application{
		Config: cfg, Logger: logger,
		Repository: repository.NewPostgresRepository(pool),
	}

	server := &http.Server{
		Addr: ":" + strconv.Itoa(cfg.Port), Handler: app.Routes(),
		IdleTimeout: time.Minute, ReadTimeout: 10 * time.Second,
		ReadHeaderTimeout: time.Second, WriteTimeout: 30 * time.Second,
	}

	logger.Info("starting HTTP server", slog.String("environment", cfg.Env), slog.String("address", server.Addr))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("HTTP server stopped", slog.Any("error", err))
		os.Exit(1)
	}
}
