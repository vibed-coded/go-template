package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vibed-coded/go-template/internal/domains/core"
	"github.com/vibed-coded/go-template/internal/domains/greetings"
	"github.com/vibed-coded/go-template/internal/rpc"
)

func main() {
	logger := core.NewLogger()
	bind := os.Getenv("GRPC_BIND")
	if bind == "" {
		bind = "127.0.0.1:50051"
	}
	listener, err := net.Listen("tcp", bind)
	if err != nil {
		logger.Error("gRPC listener failed", "error", err)
		os.Exit(1)
	}
	server := rpc.NewServer(greetings.NewService(logger), logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stopped := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(2 * time.Second):
			server.Stop()
		}
	}()
	logger.Info("gRPC server started", "bind", listener.Addr().String())
	if err := server.Serve(listener); err != nil {
		logger.Error("gRPC server stopped", "error", err)
		os.Exit(1)
	}
}
