package core

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestContextHandlerCorrelation(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(NewContextHandler(slog.NewJSONHandler(&output, &slog.HandlerOptions{AddSource: true})))
	traceID, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	spanID, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	spanContext := trace.NewSpanContext(trace.SpanContextConfig{TraceID: traceID, SpanID: spanID, TraceFlags: trace.FlagsSampled, Remote: true})
	ctx := trace.ContextWithSpanContext(WithRequestID(context.Background(), "request-123"), spanContext)
	logger.InfoContext(ctx, "Job started", "job_id", 42)
	var entry map[string]any
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{"msg": "Job started", "job_id": float64(42), "request_id": "request-123", "trace_id": traceID.String(), "span_id": spanID.String()} {
		if entry[key] != want {
			t.Errorf("%s = %#v, want %#v", key, entry[key], want)
		}
	}
	if entry["source"] == nil {
		t.Error("missing source")
	}
}

func TestContextHandlerWithAttrsAndGroups(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(NewContextHandler(slog.NewJSONHandler(&output, nil))).With("component", "worker").WithGroup("job")
	logger.InfoContext(WithRequestID(context.Background(), "request-123"), "Started", "id", 42)
	var entry map[string]any
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	job, _ := entry["job"].(map[string]any)
	if entry["component"] != "worker" || job["request_id"] != "request-123" || job["id"] != float64(42) {
		t.Fatalf("unexpected entry: %#v", entry)
	}
}
