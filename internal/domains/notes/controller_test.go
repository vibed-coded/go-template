package notes

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vibed-coded/go-template/internal/domains/core"
)

type useCasesStub struct {
	create func(context.Context, string) (Note, error)
	get    func(context.Context, int32) (Note, error)
}

func (s useCasesStub) CreateNote(ctx context.Context, text string) (Note, error) {
	return s.create(ctx, text)
}
func (s useCasesStub) GetNote(ctx context.Context, id int32) (Note, error) {
	return s.get(ctx, id)
}

func TestControllerValidationAndErrors(t *testing.T) {
	service := useCasesStub{
		create: func(_ context.Context, text string) (Note, error) { return Note{ID: 1, Text: text}, nil },
		get: func(_ context.Context, id int32) (Note, error) {
			if id == 1 {
				return Note{}, core.ErrNotFound
			}
			return Note{}, ErrUnavailable
		},
	}
	mux := http.NewServeMux()
	NewController(service, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	tests := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodPost, "/notes", `{}`, http.StatusUnprocessableEntity},
		{http.MethodPost, "/notes", `{"text":""}`, http.StatusUnprocessableEntity},
		{http.MethodPost, "/notes", `{"text":"` + strings.Repeat("x", 501) + `"}`, http.StatusUnprocessableEntity},
		{http.MethodPost, "/notes", `{"text":"ok"} {"text":"extra"}`, http.StatusUnprocessableEntity},
		{http.MethodPost, "/notes", `{"text":"ok","unknown":true}`, http.StatusUnprocessableEntity},
		{http.MethodGet, "/notes/0", "", http.StatusUnprocessableEntity},
		{http.MethodGet, "/notes/2147483648", "", http.StatusUnprocessableEntity},
		{http.MethodGet, "/notes/1", "", http.StatusNotFound},
		{http.MethodGet, "/notes/2", "", http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		mux.ServeHTTP(response, request)
		if response.Code != test.want {
			t.Errorf("%s %s: status = %d, want %d; body = %s", test.method, test.path, response.Code, test.want, response.Body)
		}
	}
}

func TestControllerUnexpectedErrorIsGeneric(t *testing.T) {
	service := useCasesStub{
		create: func(context.Context, string) (Note, error) { return Note{}, errors.New("private diagnostics") },
		get:    func(context.Context, int32) (Note, error) { return Note{}, nil },
	}
	mux := http.NewServeMux()
	NewController(service, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"text":"ok"}`)))
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "private diagnostics") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
}

func TestControllerWithoutDatabase(t *testing.T) {
	mux := http.NewServeMux()
	NewController(nil, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/notes/1", nil),
		httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"text":"ok"}`)),
	} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status = %d", request.URL, response.Code)
		}
	}
}
