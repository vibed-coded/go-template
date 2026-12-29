package notes

import (
	"errors"
	"net"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestClassifyDatabaseError(t *testing.T) {
	operational := []error{
		&net.DNSError{Err: "lookup failed", IsNotFound: true},
		&pgconn.PgError{Code: "08006"},
		&pgconn.PgError{Code: "57014"},
	}
	for _, err := range operational {
		if !errors.Is(classifyDatabaseError(err), ErrUnavailable) {
			t.Errorf("%T (%v) was not classified as unavailable", err, err)
		}
	}
	unexpected := &pgconn.PgError{Code: "42601"}
	if errors.Is(classifyDatabaseError(unexpected), ErrUnavailable) {
		t.Fatal("SQL syntax error was classified as unavailable")
	}
}
