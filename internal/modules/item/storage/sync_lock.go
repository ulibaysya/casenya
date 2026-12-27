package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ulibaysya/casenya/internal/modules/item"
)

const (
	advisoryLockArg1 = 1
	advisoryLockArg2 = 1
)

func (s *Storage) LockItemsSynchronization(ctx context.Context) (_ item.SynchronizationLock, err error) {
	var conn *pgxpool.Conn
	conn, err = s.db.Acquire(ctx)
	if err != nil {
		return item.SynchronizationLock{}, fmt.Errorf("acquiring connection: %w", err)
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
	var acquiredAt time.Time
	if err = conn.QueryRow(ctx, acquireLockSQL, advisoryLockArg1, advisoryLockArg2).Scan(&acquired, &acquiredAt); err != nil {
		return item.SynchronizationLock{}, fmt.Errorf("acquiring advisory lock: %w", err)
	}
	if !acquired {
		return item.SynchronizationLock{}, item.ErrSyncAlreadyStarted
	}

	return item.SynchronizationLock{ // TODO add logger with some unique synchronization ID
		Unlock:     synchronizationUnlockFunc(conn),
		AcquiredAt: acquiredAt,
	}, nil
}

type synchronizationConn interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Release()
}

func synchronizationUnlockFunc(c synchronizationConn) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		const lockReleaseSQL = `
			SELECT pg_advisory_unlock($1, $2);
		`
		var released bool
		err := c.QueryRow(ctx, lockReleaseSQL, advisoryLockArg1, advisoryLockArg2).Scan(&released)
		if err != nil {
			return fmt.Errorf("releasing advisory lock: %w", err)
		}
		if !released {
			return fmt.Errorf("releasing advisory lock: lock not held")
		}

		c.Release()

		return nil
	}
}
