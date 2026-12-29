package notes

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/vibed-coded/go-template/internal/domains/core"
)

type memoryNotes struct {
	notes map[int32]Note
}

func (m *memoryNotes) Add(_ context.Context, text string) (Note, error) {
	note := Note{ID: int32(len(m.notes) + 1), Text: text}
	m.notes[note.ID] = note
	return note, nil
}

func (m *memoryNotes) Find(_ context.Context, id int32) (Note, error) {
	note, ok := m.notes[id]
	if !ok {
		return Note{}, core.ErrNotFound
	}
	return note, nil
}

func TestService(t *testing.T) {
	service := NewService(&memoryNotes{notes: make(map[int32]Note)}, slog.New(slog.DiscardHandler))
	if _, err := service.GetNote(context.Background(), 1); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	created, err := service.CreateNote(context.Background(), "Example")
	if err != nil {
		t.Fatal(err)
	}
	if created != (Note{ID: 1, Text: "Example"}) {
		t.Fatalf("created = %#v", created)
	}
	found, err := service.GetNote(context.Background(), 1)
	if err != nil || found != created {
		t.Fatalf("found = %#v, err = %v", found, err)
	}
}
