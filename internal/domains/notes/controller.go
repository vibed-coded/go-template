package notes

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"unicode/utf8"

	"github.com/vibed-coded/go-template/internal/domains/core"
)

// UseCases is the behavior required by the HTTP controller.
type UseCases interface {
	CreateNote(context.Context, string) (Note, error)
	GetNote(context.Context, int32) (Note, error)
}

type Controller struct {
	service UseCases
	logger  *slog.Logger
}

func NewController(service UseCases, logger *slog.Logger) *Controller {
	return &Controller{service: service, logger: logger}
}

func (c *Controller) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /notes", c.createNote)
	mux.HandleFunc("GET /notes/{id}", c.getNote)
}

type noteInput struct {
	Text string `json:"text"`
}

func (c *Controller) createNote(w http.ResponseWriter, r *http.Request) {
	if c.service == nil {
		writeError(w, http.StatusServiceUnavailable, "Notes persistence is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input noteInput
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "Invalid note payload")
		return
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusUnprocessableEntity, "Invalid note payload")
		return
	}
	if input.Text == "" || utf8.RuneCountInString(input.Text) > 500 {
		writeError(w, http.StatusUnprocessableEntity, "Note text must contain 1 to 500 characters")
		return
	}
	note, err := c.service.CreateNote(r.Context(), input.Text)
	if err != nil {
		c.writeServiceError(w, r, err, "Unable to create note")
		return
	}
	writeJSON(w, http.StatusCreated, note)
}

func (c *Controller) getNote(w http.ResponseWriter, r *http.Request) {
	if c.service == nil {
		writeError(w, http.StatusServiceUnavailable, "Notes persistence is not configured")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id < 1 {
		writeError(w, http.StatusUnprocessableEntity, "Note ID must be between 1 and 2147483647")
		return
	}
	note, err := c.service.GetNote(r.Context(), int32(id))
	if err != nil {
		c.writeServiceError(w, r, err, "Unable to get note")
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (c *Controller) writeServiceError(w http.ResponseWriter, r *http.Request, err error, message string) {
	switch {
	case errors.Is(err, core.ErrNotFound):
		writeError(w, http.StatusNotFound, "Note not found")
	case errors.Is(err, ErrUnavailable):
		writeError(w, http.StatusServiceUnavailable, "Notes store unavailable")
	default:
		c.logger.ErrorContext(r.Context(), message, "error", err)
		writeError(w, http.StatusInternalServerError, message)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
