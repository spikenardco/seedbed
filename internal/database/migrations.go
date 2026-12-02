package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Migrations(db *sql.DB) (*goose.Provider, error) {
	source, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, err
	}

	return goose.NewProvider(goose.DialectSQLite3, db, source, goose.WithDisableGlobalRegistry(true))
}

// Ready reads history directly because Goose inspection methods can create its version table.
func Ready(ctx context.Context, db *sql.DB) error {
	provider, err := Migrations(db)
	if err != nil {
		return err
	}

	rows, err := db.QueryContext(ctx, `SELECT version_id, is_applied FROM goose_db_version ORDER BY id`)
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}
	defer rows.Close()

	applied := make(map[int64]bool)
	for rows.Next() {
		var version int64
		var active bool
		if err := rows.Scan(&version, &active); err != nil {
			return err
		}
		applied[version] = active
	}

	if err := rows.Err(); err != nil {
		return err
	}
	delete(applied, 0)
	for _, source := range provider.ListSources() {
		if !applied[source.Version] {
			return fmt.Errorf("migration %d pending; restart with the matching binary", source.Version)
		}
		delete(applied, source.Version)
	}

	for version, active := range applied {
		if active {
			return fmt.Errorf("database migration %d is newer than or absent from this binary", version)
		}
	}

	return nil
}
