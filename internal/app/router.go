package app

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/google/uuid"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/vibed-coded/go-template/internal/domains/core"
	"github.com/vibed-coded/go-template/internal/domains/greetings"
	"github.com/vibed-coded/go-template/internal/domains/notes"
)

func newHandler(database *sql.DB, logger *slog.Logger, tracerProvider trace.TracerProvider) http.Handler {
	mux := http.NewServeMux()
	greetings.NewController(greetings.NewService(logger), logger).RegisterRoutes(mux)
	var notesService notes.UseCases
	if database != nil {
		notesService = notes.NewService(notes.NewPostgresRepository(database), logger)
	}
	notes.NewController(notesService, logger).RegisterRoutes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeHealth(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if database != nil && !databaseReady(r.Context(), database) {
			writeHealth(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		writeHealth(w, http.StatusOK, "ready")
	})

	if tracerProvider == nil {
		return requestLogging(logger, recoverPanics(logger, mux))
	}
	handler := requestLogging(logger, recoverPanics(logger, otelhttp.RouteMiddleware(mux)))
	return otelhttp.NewHandler(handler, "http.server",
		otelhttp.WithTracerProvider(tracerProvider),
		otelhttp.WithPropagators(propagation.TraceContext{}),
		otelhttp.WithRouteTracking(),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			if _, route, ok := strings.Cut(r.Pattern, " "); ok {
				return r.Method + " " + route
			}
			return r.Method
		}),
	)
}

func writeHealth(w http.ResponseWriter, status int, value string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": value})
}

func requestLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := uuid.NewString()
		w.Header().Set("X-Request-ID", requestID)
		ctx := core.WithRequestID(r.Context(), requestID)
		logger.InfoContext(ctx, "Incoming request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func recoverPanics(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}
				logger.ErrorContext(r.Context(), "HTTP request panic", "stack", string(debug.Stack()))
				writeHealth(w, http.StatusInternalServerError, "error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
