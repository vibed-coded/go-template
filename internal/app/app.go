package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/otel/trace"

	"github.com/vibed-coded/go-template/internal/domains/core"
)

// Application owns process resources and the root HTTP handler.
type Application struct {
	Handler        http.Handler
	database       *sql.DB
	tracerProvider interface{ Shutdown(context.Context) error }
}

// New builds an application from environment configuration.
func New(ctx context.Context) (*Application, error) {
	logger := core.NewLogger()
	var provider interface{ Shutdown(context.Context) error }
	var tracerProvider trace.TracerProvider
	if os.Getenv("APP_TRACING_ENABLED") == "true" {
		configured, err := newTracerProvider(ctx)
		if err != nil {
			return nil, err
		}
		provider = configured
		tracerProvider = configured
	}

	var database *sql.DB
	if url := os.Getenv("DATABASE_URL"); url != "" {
		var err error
		database, err = openDatabase(url)
		if err != nil {
			if provider != nil {
				_ = provider.Shutdown(ctx)
			}
			return nil, fmt.Errorf("configure database: %w", err)
		}
	}

	return &Application{
		Handler:        newHandler(database, logger, tracerProvider),
		database:       database,
		tracerProvider: provider,
	}, nil
}

func openDatabase(url string) (*sql.DB, error) {
	config, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	config.ConnectTimeout = 3 * time.Second
	config.RuntimeParams["statement_timeout"] = "3000"
	database := stdlib.OpenDB(*config)
	database.SetMaxOpenConns(10)
	database.SetMaxIdleConns(2)
	database.SetConnMaxLifetime(30 * time.Minute)
	return database, nil
}

// Close releases database and tracing resources.
func (a *Application) Close(ctx context.Context) error {
	var errs []error
	if a.database != nil {
		errs = append(errs, a.database.Close())
	}
	if a.tracerProvider != nil {
		errs = append(errs, a.tracerProvider.Shutdown(ctx))
	}
	return errors.Join(errs...)
}

func databaseReady(ctx context.Context, database *sql.DB) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return database.PingContext(ctx) == nil
}
