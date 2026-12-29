package greetings

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type greeterFunc func(context.Context, string) (Greeting, error)

func (f greeterFunc) Greet(ctx context.Context, name string) (Greeting, error) {
	return f(ctx, name)
}

func TestControllerGreeting(t *testing.T) {
	service := greeterFunc(func(_ context.Context, name string) (Greeting, error) {
		return Greeting{Greeting: "Hello, " + name + "!"}, nil
	})
	mux := http.NewServeMux()
	NewController(service, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/greetings/Ada", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	var greeting Greeting
	if err := json.NewDecoder(response.Body).Decode(&greeting); err != nil {
		t.Fatal(err)
	}
	if greeting.Greeting != "Hello, Ada!" {
		t.Fatalf("greeting = %q", greeting.Greeting)
	}
}

func TestControllerDoesNotLeakServiceErrors(t *testing.T) {
	service := greeterFunc(func(context.Context, string) (Greeting, error) {
		return Greeting{}, errors.New("private diagnostics")
	})
	mux := http.NewServeMux()
	NewController(service, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/greetings/Ada", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", response.Code)
	}
	if body := response.Body.String(); body == "" || !json.Valid(response.Body.Bytes()) || strings.Contains(body, "private diagnostics") {
		t.Fatalf("unexpected response: %s", body)
	}
}
