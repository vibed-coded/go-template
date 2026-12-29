package migrations

import "testing"

func TestUpRejectsNonPostgresURL(t *testing.T) {
	if err := Up("file:test.db"); err == nil {
		t.Fatal("expected invalid database URL error")
	}
}
