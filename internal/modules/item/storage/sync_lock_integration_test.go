//go:build integration

// TODO probably we should assert synchronizations objects and check fields
package storage

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func TestLockItemsSynchronization(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	strg := New(pkgslog.DiscardLogger, db)

	ctx := t.Context()

	syncLock, err := strg.LockItemsSynchronization(ctx)
	r.NoError(err, "starting sync")
	r.NotNil(syncLock)
	r.Equal(int32(1), db.Stat().AcquiredConns(), "number of acquired conns after sync start")

	var acquiredLock bool
	r.NoError(db.QueryRow(ctx, "SELECT pg_try_advisory_lock(1,1)").Scan(&acquiredLock), "trying get advisory lock")
	r.Equal(false, acquiredLock, "successfully locked, expected fail")

	r.NoError(syncLock.Unlock(ctx), "ending sync")
	r.Equal(int32(0), db.Stat().AcquiredConns(), "number of acquired conns after sync end")
}

func TestLockItemsSynchronization_AlreadyStarted(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx := t.Context()

	c, err := db.Acquire(ctx)
	defer c.Release()
	r.NoError(err, "acquring db connection")

	var acquiredLock bool
	r.NoError(c.QueryRow(ctx, "SELECT pg_try_advisory_lock(1,1)").Scan(&acquiredLock), "acquring advisory lock")
	r.True(acquiredLock, "unsuccessfully acquired lock")

	strg := New(pkgslog.DiscardLogger, db)

	sync, err := strg.LockItemsSynchronization(ctx)
	r.ErrorIs(err, item.ErrSyncAlreadyStarted)
	r.Zero(sync)
	r.Equal(int32(1), db.Stat().AcquiredConns(), "number of acquired conns after unsuccessful sync start", "1 is our lock")
}

// TODO test case when unlock gets false when unlocking advisory lock
// (impossible case, but we should test it)
