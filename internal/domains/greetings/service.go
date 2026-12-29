package greetings

import (
	"context"
	"fmt"
	"log/slog"
)

// Greeting is the result of the greeting use case.
type Greeting struct {
	Greeting string `json:"greeting"`
}

// Service owns greeting behavior independently of any transport.
type Service struct {
	logger *slog.Logger
}

func NewService(logger *slog.Logger) *Service {
	return &Service{logger: logger}
}

func (s *Service) Greet(ctx context.Context, name string) (Greeting, error) {
	greeting := Greeting{Greeting: fmt.Sprintf("Hello, %s!", name)}
	s.logger.InfoContext(ctx, "Greeting generated", "greeting", greeting.Greeting)
	return greeting, nil
}
