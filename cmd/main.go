package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/sikozonpc/ecom/internal/env"
)

func main() {
	ctx := context.Background()

	// Inside cmd/main.go
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			// Change the default fallback string here:
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=dj password=@Djha15526 dbname=ecom sslmode=disable"),
		},
	}

	// Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	logger.Info("connected to database", "dsn", cfg.db.dsn)

	api := application{
		config: cfg,
		db:     conn,
	}
	if err := api.run(api.mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
