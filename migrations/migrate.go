package migrations

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// Up applies pending migrations. Application startup never calls it.
func Up(databaseURL string) (err error) {
	u, parseErr := url.Parse(databaseURL)
	if parseErr != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return errors.New("expected a postgres:// or postgresql:// database URL")
	}
	u.Scheme = "pgx5" // Driver name used by golang-migrate, not by the application.
	source, err := iofs.New(files, ".")
	if err != nil {
		return err
	}
	migration, err := migrate.NewWithSourceInstance("iofs", source, u.String())
	if err != nil {
		return fmt.Errorf("open migration database: %w", err)
	}
	defer func() {
		sourceErr, databaseErr := migration.Close()
		err = errors.Join(err, sourceErr, databaseErr)
	}()
	if err := migration.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
