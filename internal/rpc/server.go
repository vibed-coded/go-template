package rpc

import (
	"context"
	"log/slog"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vibed-coded/go-template/internal/domains/greetings"
	greetingsv1 "github.com/vibed-coded/go-template/internal/rpc/v1"
)

type greetingService struct {
	greetingsv1.UnimplementedGreetingServiceServer
	service greetings.Greeter
	logger  *slog.Logger
}

// NewServer exposes the greetings use case over gRPC.
func NewServer(service greetings.Greeter, logger *slog.Logger) *grpc.Server {
	server := grpc.NewServer()
	greetingsv1.RegisterGreetingServiceServer(server, &greetingService{service: service, logger: logger})
	return server
}

func (s *greetingService) Greet(ctx context.Context, request *greetingsv1.GreetRequest) (*greetingsv1.GreetReply, error) {
	if request == nil || strings.TrimSpace(request.Name) == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	greeting, err := s.service.Greet(ctx, request.Name)
	if err != nil {
		s.logger.ErrorContext(ctx, "Greeting RPC failed", "error", err)
		return nil, status.Error(codes.Internal, "Unable to generate greeting")
	}
	return &greetingsv1.GreetReply{Greeting: greeting.Greeting}, nil
}
