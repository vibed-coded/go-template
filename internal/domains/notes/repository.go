package notes

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/vibed-coded/go-template/internal/domains/core"
)

// PostgresRepository owns SQL statements for notes.
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Add(ctx context.Context, text string) (Note, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var note Note
	err := r.db.QueryRowContext(ctx,
		"INSERT INTO notes (text) VALUES ($1) RETURNING id, text", text,
	).Scan(&note.ID, &note.Text)
	return note, classifyDatabaseError(err)
}

func (r *PostgresRepository) Find(ctx context.Context, id int32) (Note, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var note Note
	err := r.db.QueryRowContext(ctx, "SELECT id, text FROM notes WHERE id = $1", id).
		Scan(&note.ID, &note.Text)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, core.ErrNotFound
	}
	return note, classifyDatabaseError(err)
}

func classifyDatabaseError(err error) error {
	var netErr net.Error
	var connectErr *pgconn.ConnectError
	var pgErr *pgconn.PgError
	if errors.As(err, &netErr) || errors.As(err, &connectErr) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, driver.ErrBadConn) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "08") ||
		strings.HasPrefix(pgErr.Code, "53") || strings.HasPrefix(pgErr.Code, "57")) {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return err
}
