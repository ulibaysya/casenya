package synchronizer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ulibaysya/casenya/internal/modules/item"
)

const (
	advisoryLockArg1 = 1
	advisoryLockArg2 = 1
)

func (s *Synchronizer) StartSync(ctx context.Context) (_ item.Synchronization, err error) {
	var conn *pgxpool.Conn
	conn, err = s.db.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquiring connection: %w", err)
	}
	defer func() {
		if err != nil && conn != nil {
			conn.Release()
		}
	}()

	const acquireLockSQL = `
		SELECT pg_try_advisory_lock($1, $2), now();
	`
	var acquired bool
	var start time.Time
	if err = conn.QueryRow(ctx, acquireLockSQL, advisoryLockArg1, advisoryLockArg2).Scan(&acquired, &start); err != nil {
		return nil, fmt.Errorf("acquiring advisory lock: %w", err)
	}
	if !acquired {
		return nil, item.ErrSyncAlreadyStarted
	}

	return &synchronization{
		// TODO add logger with some unique synchronization ID
		logger: s.logger,
		conn:   conn,
		start:  start,
	}, nil
}

type syncConn interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Begin(ctx context.Context) (pgx.Tx, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Release()
}

type synchronization struct {
	logger *slog.Logger
	conn   syncConn
	start  time.Time
}

func (s *synchronization) End(ctx context.Context) error {
	const lockReleaseSQL = `
		SELECT pg_advisory_unlock($1, $2);
	`
	var released bool
	err := s.conn.QueryRow(ctx, lockReleaseSQL, advisoryLockArg1, advisoryLockArg2).Scan(&released)
	if err != nil {
		return fmt.Errorf("releasing advisory lock: %w", err)
	}
	if !released {
		return fmt.Errorf("releasing advisory lock: lock not held")
	}

	s.conn.Release()

	return nil
}
