package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const schemaVersion int64 = 2
const migrationLockID int64 = 0x70676d6967726174

type Store struct {
	Pool *pgxpool.Pool
}

type sqlMigration struct {
	version int64
	name    string
	upSQL   string
}

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.New("invalid DATABASE_URL")
	}
	config.MaxConns = 10
	if value := os.Getenv("DATABASE_MAX_CONNECTIONS"); value != "" {
		n, parseErr := strconv.ParseInt(value, 10, 32)
		if parseErr != nil || n < 1 || n > 100 {
			return nil, errors.New("DATABASE_MAX_CONNECTIONS must be between 1 and 100")
		}
		config.MaxConns = int32(n)
	}
	config.MinConns = 0
	config.MaxConnIdleTime = 5 * time.Minute
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		pool, openErr := pgxpool.NewWithConfig(attemptCtx, config)
		if openErr == nil {
			openErr = pool.Ping(attemptCtx)
			if openErr == nil {
				cancel()
				return &Store{Pool: pool}, nil
			}
			pool.Close()
		}
		cancel()
		lastErr = openErr
		if attempt < 4 {
			timer := time.NewTimer(2 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
	}
	return nil, fmt.Errorf("connect to PostgreSQL failed after retries: %T", lastErr)
}

func (s *Store) Close() { s.Pool.Close() }

func loadMigrations(fsys fs.FS) ([]sqlMigration, error) {
	entries, err := fs.ReadDir(fsys, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	seen := make(map[int64]bool, len(entries))
	migrations := make([]sqlMigration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		prefix, _, ok := strings.Cut(entry.Name(), "_")
		if !ok {
			return nil, fmt.Errorf("invalid migration filename %q", entry.Name())
		}
		version, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil || version <= 0 {
			return nil, fmt.Errorf("invalid migration version in %q", entry.Name())
		}
		if seen[version] {
			return nil, fmt.Errorf("duplicate migration version %d", version)
		}
		seen[version] = true
		raw, err := fs.ReadFile(fsys, "migrations/"+entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", entry.Name(), err)
		}
		sqlText := strings.TrimSpace(string(raw))
		if sqlText == "" {
			return nil, fmt.Errorf("migration %q is empty", entry.Name())
		}
		migrations = append(migrations, sqlMigration{version: version, name: entry.Name(), upSQL: sqlText})
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].version < migrations[j].version })
	return migrations, nil
}

const createVersionTableSQL = `CREATE TABLE IF NOT EXISTS schema_migrations (
	version bigint PRIMARY KEY,
	applied_at timestamptz NOT NULL DEFAULT now()
)`

func (s *Store) Migrate(ctx context.Context) error {
	migrations, err := loadMigrations(migrationFiles)
	if err != nil {
		return err
	}
	var target int64
	if len(migrations) > 0 {
		target = migrations[len(migrations)-1].version
	}
	if target != schemaVersion {
		return fmt.Errorf("migration sources target %d, expected %d", target, schemaVersion)
	}

	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err = conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLockID); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.Exec(unlockCtx, "SELECT pg_advisory_unlock($1)", migrationLockID)
	}()

	if _, err = conn.Exec(ctx, createVersionTableSQL); err != nil {
		return fmt.Errorf("ensure version table: %w", err)
	}

	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return fmt.Errorf("inspect migrations: %w", err)
	}
	applied := make(map[int64]bool)
	var current int64
	for rows.Next() {
		var v int64
		if err = rows.Scan(&v); err != nil {
			rows.Close()
			return fmt.Errorf("inspect migrations: %w", err)
		}
		applied[v] = true
		if v > current {
			current = v
		}
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("inspect migrations: %w", err)
	}
	if current > target {
		return fmt.Errorf("database schema version %d is newer than supported version %d", current, target)
	}

	for _, m := range migrations {
		if applied[m.version] {
			continue
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin migration %d (%s): %w", m.version, m.name, err)
		}
		if _, err = tx.Exec(ctx, m.upSQL); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %d (%s): %w", m.version, m.name, err)
		}
		if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", m.version); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %d (%s): %w", m.version, m.name, err)
		}
		if err = tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %d (%s): %w", m.version, m.name, err)
		}
		current = m.version
	}

	if current != target {
		return fmt.Errorf("database schema version %d, expected %d", current, target)
	}
	return nil
}

func (s *Store) Ready(ctx context.Context) error {
	if err := s.Pool.Ping(ctx); err != nil {
		return fmt.Errorf("database unavailable: %w", err)
	}
	var version int64
	if err := s.Pool.QueryRow(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version != schemaVersion {
		return fmt.Errorf("database schema version %d, expected %d", version, schemaVersion)
	}
	return nil
}

func (s *Store) Versions(ctx context.Context) (int64, int64, error) {
	migrations, err := loadMigrations(migrationFiles)
	if err != nil {
		return 0, 0, err
	}
	var target int64
	if len(migrations) > 0 {
		target = migrations[len(migrations)-1].version
	}
	var tableName *string
	if err := s.Pool.QueryRow(ctx, "SELECT to_regclass('schema_migrations')::text").Scan(&tableName); err != nil {
		return 0, target, err
	}
	if tableName == nil {
		return 0, target, nil
	}
	var current int64
	if err := s.Pool.QueryRow(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&current); err != nil {
		return 0, target, err
	}
	return current, target, nil
}
