package notes

import (
	"context"
	"errors"
	"log/slog"
)

// ErrUnavailable indicates that the notes store cannot currently complete an operation.
var ErrUnavailable = errors.New("notes store unavailable")

// Note is the persisted notes entity.
type Note struct {
	ID   int32  `json:"id"`
	Text string `json:"text"`
}

// Repository owns persistence operations used by the notes service.
type Repository interface {
	Add(context.Context, string) (Note, error)
	Find(context.Context, int32) (Note, error)
}

// Service owns notes use cases independently of HTTP and SQL.
type Service struct {
	repository Repository
	logger     *slog.Logger
}

func NewService(repository Repository, logger *slog.Logger) *Service {
	return &Service{repository: repository, logger: logger}
}

func (s *Service) CreateNote(ctx context.Context, text string) (Note, error) {
	note, err := s.repository.Add(ctx, text)
	if err != nil {
		return Note{}, err
	}
	s.logger.InfoContext(ctx, "Note created", "note_id", note.ID)
	return note, nil
}

func (s *Service) GetNote(ctx context.Context, id int32) (Note, error) {
	return s.repository.Find(ctx, id)
}
