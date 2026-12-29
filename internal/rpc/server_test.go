package rpc

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/vibed-coded/go-template/internal/domains/greetings"
	greetingsv1 "github.com/vibed-coded/go-template/internal/rpc/v1"
)

type greeterFunc func(context.Context, string) (greetings.Greeting, error)

func (f greeterFunc) Greet(ctx context.Context, name string) (greetings.Greeting, error) {
	return f(ctx, name)
}

func testClient(t *testing.T, service greetings.Greeter) greetingsv1.GreetingServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := NewServer(service, slog.New(slog.DiscardHandler))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	connection, err := grpc.DialContext(ctx, "passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return greetingsv1.NewGreetingServiceClient(connection)
}

func TestGreetingRPC(t *testing.T) {
	client := testClient(t, greetings.NewService(slog.New(slog.DiscardHandler)))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reply, err := client.Greet(ctx, &greetingsv1.GreetRequest{Name: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Greeting != "Hello, Ada!" {
		t.Fatalf("greeting = %q", reply.Greeting)
	}
}

func TestGreetingRPCRejectsMissingName(t *testing.T) {
	client := testClient(t, greetings.NewService(slog.New(slog.DiscardHandler)))
	for _, name := range []string{"", "  "} {
		_, err := client.Greet(context.Background(), &greetingsv1.GreetRequest{Name: name})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("name %q: code = %s, err = %v", name, status.Code(err), err)
		}
	}
}

func TestGreetingRPCDoesNotLeakUnexpectedErrors(t *testing.T) {
	client := testClient(t, greeterFunc(func(context.Context, string) (greetings.Greeting, error) {
		return greetings.Greeting{}, errors.New("private diagnostics")
	}))
	_, err := client.Greet(context.Background(), &greetingsv1.GreetRequest{Name: "Ada"})
	if status.Code(err) != codes.Internal {
		t.Fatalf("code = %s, err = %v", status.Code(err), err)
	}
	if status.Convert(err).Message() != "Unable to generate greeting" || strings.Contains(err.Error(), "private diagnostics") {
		t.Fatalf("unexpected error: %v", err)
	}
}
