package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/urlspace/api/internal/config"
	"github.com/urlspace/api/internal/db"
	"github.com/urlspace/api/internal/postgres"
)

func run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("missing required environment variables: DATABASE_URL")
	}

	pool, err := postgres.Connect(databaseURL, nil)
	if err != nil {
		return err
	}
	defer pool.Close()

	queries := db.New(pool)

	// repos
	userRepo := postgres.NewUserRepository(queries)
	sessionRepo := postgres.NewSessionRepository(queries)

	sessions, err := sessionRepo.DeleteExpired(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", err)
	}
	slog.InfoContext(ctx, "deleted expired sessions", slog.Int64("count", sessions))

	users, err := userRepo.DeleteUnverified(ctx, time.Now().Add(-config.UnverifiedUserRetention))
	if err != nil {
		return fmt.Errorf("failed to delete unverified users: %w", err)
	}
	slog.InfoContext(ctx, "deleted unverified users", slog.Int64("count", users))

	emailChanges, err := userRepo.ClearExpiredEmailChanges(ctx)
	if err != nil {
		return fmt.Errorf("failed to clear expired email changes: %w", err)
	}
	slog.InfoContext(ctx, "cleared expired email changes", slog.Int64("count", emailChanges))

	passwordResets, err := userRepo.ClearExpiredPasswordResets(ctx)
	if err != nil {
		return fmt.Errorf("failed to clear expired password resets: %w", err)
	}
	slog.InfoContext(ctx, "cleared expired password resets", slog.Int64("count", passwordResets))

	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(context.Background()); err != nil {
		slog.Error("fatal error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
