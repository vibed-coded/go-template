package greetings

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/vibed-coded/go-template/internal/domains/core"
)

func TestGreet(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(core.NewContextHandler(slog.NewJSONHandler(&output, nil)))
	service := NewService(logger)
	ctx := core.WithRequestID(context.Background(), "request-123")
	greeting, err := service.Greet(ctx, "Ada")
	if err != nil {
		t.Fatal(err)
	}
	if greeting.Greeting != "Hello, Ada!" {
		t.Fatalf("got %q", greeting.Greeting)
	}
	var entry map[string]any
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["msg"] != "Greeting generated" || entry["greeting"] != "Hello, Ada!" || entry["request_id"] != "request-123" {
		t.Fatalf("unexpected log entry: %#v", entry)
	}
}
