// Package store provides a store which provides methods to interface with the database and the configuration.
package store

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"yapp"

	"github.com/rubenv/sql-migrate"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan"
)

// TEMPOARY!!!
// Instead of rewiring the things just to make New concurrent-safe for tests, we have this silly hack.
// There is no way for New to get called more than once, let alone concurrently, so this effectively does not affect anything.
var globalLock = &sync.Mutex{} //nolint:gochecknoglobals

// Store holds persistent structs across requests as well as some wrapper functions around database operations that are not associated with any request.
type Store struct {
	DB     bob.DB
	Config *Config
}

func New(config *Config) (*Store, error) {
	database, err := bob.Open(config.Database.Driver, config.Database.Source)
	if err != nil {
		return nil, err
	}

	globalLock.Lock()
	times, err := migrate.Exec(database.DB, config.Database.Driver, yapp.Migrations(), migrate.Up)
	globalLock.Unlock()

	if err != nil {
		return nil, err
	}
	slog.Info("Applied migrations!", slog.Int("migrations", times))
	if err := database.Ping(); err != nil {
		return nil, err
	}

	return &Store{
		DB:     database,
		Config: config,
	}, nil
}

func (s *Store) Close() error {
	if err := s.DB.Close(); err != nil {
		return err
	}

	return nil
}

// Redirects calls to s.DB.QueryContext.
//
//nolint:ireturn
func (s *Store) QueryContext(ctx context.Context, query string, args ...any) (scan.Rows, error) {
	return s.DB.QueryContext(ctx, query, args...)
}

// Redirects calls to s.DB.ExecContext.
func (s *Store) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.DB.ExecContext(ctx, query, args...)
}
