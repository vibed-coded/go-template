package greetings

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

var benchmarkNames = [...]string{"Ada", "Grace", "Linus", "Margaret"}

func BenchmarkGreetings(b *testing.B) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := NewService(logger)
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; b.Loop(); index++ {
		if _, err := service.Greet(ctx, benchmarkNames[index%len(benchmarkNames)]); err != nil {
			b.Fatal(err)
		}
	}
}
