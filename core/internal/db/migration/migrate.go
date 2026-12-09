package migration

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// NewPgx returns a migrator reading the embedded MigrationsFS. The
// returned cleanup closes the migrator and its pool and must be called exactly once; it is nil
// on error.
func NewPgx(
	ctx context.Context,
	databaseURL string,
	logger *slog.Logger,
) (*migrate.Migrate, func(), error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("pgxpool.New: %w", err)
	}

	srcDriver, err := iofs.New(MigrationsFS, "migrations")
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("iofs source: %w", err)
	}

	db := stdlib.OpenDBFromPool(pool)

	dbDriver, err := migratepgx.WithInstance(db, &migratepgx.Config{
		MigrationsTable:       "",
		DatabaseName:          "",
		SchemaName:            "",
		StatementTimeout:      0,
		MigrationsTableQuoted: false,
		MultiStatementEnabled: false,
		MultiStatementMaxSize: 0,
	})
	if err != nil {
		if closeErr := db.Close(); closeErr != nil {
			logger.WarnContext(ctx, "failed to close db after driver init error", "error", closeErr)
		}
		pool.Close()
		return nil, nil, fmt.Errorf("pgx migrate driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", srcDriver, "pgx", dbDriver)
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("migrate instance: %w", err)
	}

	cleanup := func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			logger.WarnContext(ctx, "migrate source close failed", "error", srcErr)
		}
		if dbErr != nil {
			logger.WarnContext(ctx, "migrate db close failed", "error", dbErr)
		}
		pool.Close()
	}

	return m, cleanup, nil
}
