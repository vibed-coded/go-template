package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/vibed-coded/go-template/internal/domains/core"
	"github.com/vibed-coded/go-template/migrations"
)

func testLogger(output *bytes.Buffer) *slog.Logger {
	return slog.New(core.NewContextHandler(slog.NewJSONHandler(output, nil)))
}

func performRequest(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	handler.ServeHTTP(response, request)
	return response
}

func TestHTTPWithoutDatabase(t *testing.T) {
	var logs bytes.Buffer
	handler := newHandler(nil, testLogger(&logs), nil)
	tests := []struct {
		method, path, body string
		status             int
		response           string
	}{
		{http.MethodGet, "/healthz", "", http.StatusOK, `{"status":"ok"}`},
		{http.MethodGet, "/readyz", "", http.StatusOK, `{"status":"ready"}`},
		{http.MethodGet, "/greetings/Ada", "", http.StatusOK, `{"greeting":"Hello, Ada!"}`},
		{http.MethodGet, "/notes/1", "", http.StatusServiceUnavailable, `{"error":"Notes persistence is not configured"}`},
	}
	for _, test := range tests {
		response := performRequest(handler, test.method, test.path, test.body)
		if response.Code != test.status || strings.TrimSpace(response.Body.String()) != test.response {
			t.Errorf("%s: status = %d, body = %s", test.path, response.Code, response.Body)
		}
		if _, err := uuid.Parse(response.Header().Get("X-Request-ID")); err != nil {
			t.Errorf("invalid request ID: %v", err)
		}
	}
	if !strings.Contains(logs.String(), `"request_id"`) || !strings.Contains(logs.String(), `"greeting":"Hello, Ada!"`) {
		t.Fatalf("missing correlated logs: %s", logs.String())
	}
}

func TestRequestIDsAreUnique(t *testing.T) {
	handler := newHandler(nil, slog.New(slog.DiscardHandler), nil)
	first := performRequest(handler, http.MethodGet, "/healthz", "").Header().Get("X-Request-ID")
	second := performRequest(handler, http.MethodGet, "/healthz", "").Header().Get("X-Request-ID")
	firstID, err := uuid.Parse(first)
	if err != nil || firstID.Version() != 4 || first == second {
		t.Fatalf("request IDs %q and %q are not distinct UUIDv4 values", first, second)
	}
}

func TestDatabaseOutagePreservesLivenessAndGreetings(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()
	database, err := openDatabase("postgres://postgres:test@" + address + "/app?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	handler := newHandler(database, slog.New(slog.DiscardHandler), nil)
	for _, test := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, "/healthz", "", http.StatusOK},
		{http.MethodGet, "/readyz", "", http.StatusServiceUnavailable},
		{http.MethodGet, "/notes/1", "", http.StatusServiceUnavailable},
		{http.MethodPost, "/notes", `{"text":"Example"}`, http.StatusServiceUnavailable},
		{http.MethodGet, "/greetings/Ada", "", http.StatusOK},
	} {
		response := performRequest(handler, test.method, test.path, test.body)
		if response.Code != test.status {
			t.Errorf("%s: status = %d, want %d; body = %s", test.path, response.Code, test.status, response.Body)
		}
	}
}

func TestRequestTraceAndLogCorrelation(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	defer provider.Shutdown(context.Background())
	var logs bytes.Buffer
	handler := newHandler(nil, testLogger(&logs), provider)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/greetings/Ada", nil)
	const traceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	const parentID = "00f067aa0ba902b7"
	request.Header.Set("traceparent", "00-"+traceID+"-"+parentID+"-01")
	request.Header.Set("Authorization", "secret")
	handler.ServeHTTP(response, request)
	spans := exporter.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("spans = %d", len(spans))
	}
	span := spans[0]
	if span.SpanKind != trace.SpanKindServer || span.SpanContext.TraceID().String() != traceID || span.Parent.SpanID().String() != parentID {
		t.Fatalf("unexpected span: %#v", span)
	}
	var route string
	for _, attr := range span.Attributes {
		if attr.Key == attribute.Key("http.route") {
			route = attr.Value.AsString()
		}
		if strings.HasPrefix(string(attr.Key), "http.request.header.") {
			t.Errorf("captured request header %s", attr.Key)
		}
	}
	if route != "/greetings/{name}" || span.Name != "GET /greetings/{name}" {
		t.Errorf("span name = %q, route = %q", span.Name, route)
	}
	correlated := 0
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry["msg"] != "Incoming request" && entry["msg"] != "Greeting generated" {
			continue
		}
		correlated++
		if entry["trace_id"] != traceID || entry["span_id"] != span.SpanContext.SpanID().String() || entry["request_id"] != response.Header().Get("X-Request-ID") {
			t.Errorf("uncorrelated entry: %#v", entry)
		}
	}
	if correlated != 2 {
		t.Fatalf("correlated logs = %d; logs = %s", correlated, logs.String())
	}
}

func TestTracingIsOffByDefault(t *testing.T) {
	t.Setenv("APP_TRACING_ENABLED", "")
	t.Setenv("DATABASE_URL", "")
	application, err := New(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close(context.Background())
	if application.tracerProvider != nil {
		t.Fatal("tracing was configured")
	}
}

func TestInvalidTracingConfiguration(t *testing.T) {
	t.Setenv("APP_TRACING_ENABLED", "true")
	t.Setenv("OTEL_TRACES_EXPORTER", "invalid")
	if _, err := New(context.Background()); err == nil {
		t.Fatal("expected an exporter configuration error")
	}
	t.Setenv("OTEL_TRACES_EXPORTER", "otlp")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "grpc")
	if _, err := New(context.Background()); err == nil {
		t.Fatal("expected a protocol configuration error")
	}
}

func TestPanicRecoveryDoesNotLeakDiagnostics(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	handler := requestLogging(logger, recoverPanics(logger, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("private diagnostics")
	})))
	response := performRequest(handler, http.MethodGet, "/panic", "")
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "private diagnostics") || response.Header().Get("X-Request-ID") == "" {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
}

func TestNotesPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	if err := migrations.Up(url); err != nil {
		t.Fatal(err)
	}
	database, err := openDatabase(url)
	if err != nil {
		t.Fatal(err)
	}
	handler := newHandler(database, slog.New(slog.DiscardHandler), nil)
	response := performRequest(handler, http.MethodGet, "/readyz", "")
	if response.Code != http.StatusOK {
		t.Fatalf("readiness: %d %s", response.Code, response.Body)
	}
	text := fmt.Sprintf("Stored in PostgreSQL by %s", t.Name())
	created := performRequest(handler, http.MethodPost, "/notes", `{"text":"`+text+`"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}
	var note struct {
		ID   int32  `json:"id"`
		Text string `json:"text"`
	}
	if err := json.NewDecoder(created.Body).Decode(&note); err != nil {
		t.Fatal(err)
	}
	if note.Text != text || note.ID < 1 {
		t.Fatalf("created note = %#v", note)
	}
	found := performRequest(handler, http.MethodGet, fmt.Sprintf("/notes/%d", note.ID), "")
	if found.Code != http.StatusOK || !strings.Contains(found.Body.String(), text) {
		t.Fatalf("find: %d %s", found.Code, found.Body)
	}
	missing := performRequest(handler, http.MethodGet, "/notes/2147483647", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing: %d %s", missing.Code, missing.Body)
	}
}
