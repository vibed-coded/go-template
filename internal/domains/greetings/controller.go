package greetings

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Greeter is the behavior required by the HTTP controller.
type Greeter interface {
	Greet(context.Context, string) (Greeting, error)
}

type Controller struct {
	service Greeter
	logger  *slog.Logger
}

func NewController(service Greeter, logger *slog.Logger) *Controller {
	return &Controller{service: service, logger: logger}
}

func (c *Controller) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /greetings/{name}", c.getGreeting)
}

func (c *Controller) getGreeting(w http.ResponseWriter, r *http.Request) {
	greeting, err := c.service.Greet(r.Context(), r.PathValue("name"))
	if err != nil {
		c.logger.ErrorContext(r.Context(), "Greeting request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "Unable to generate greeting")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(greeting); err != nil {
		c.logger.ErrorContext(r.Context(), "Write greeting response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
