//go:build integration

// TODO probably we should assert synchronizations objects and check fields
package synchronizer

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func TestSynchronizer_StartSync(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	syncer := New(pkgslog.DiscardLogger, db)

	ctx := t.Context()

	sync, err := syncer.StartSync(ctx)
	r.NoError(err, "starting sync")
	r.NotNil(sync)
	r.Equal(int32(1), db.Stat().AcquiredConns(), "number of acquired conns after sync start")

	var acquiredLock bool
	r.NoError(db.QueryRow(ctx, "SELECT pg_try_advisory_lock(1,1)").Scan(&acquiredLock), "trying get advisory lock")
	r.Equal(false, acquiredLock, "successfully locked, expected fail")

	r.NoError(sync.End(ctx), "ending sync")
}

func TestSynchronizer_StartAlreadyStartedSync(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	ctx := t.Context()

	c, err := db.Acquire(ctx)
	defer c.Release()
	r.NoError(err, "acquring db connection")

	var acquiredLock bool
	r.NoError(c.QueryRow(ctx, "SELECT pg_try_advisory_lock(1,1)").Scan(&acquiredLock), "acquring advisory lock")
	r.Equal(true, acquiredLock, "unsuccessfully acquired lock")

	syncer := New(pkgslog.DiscardLogger, db)

	sync, err := syncer.StartSync(ctx)
	if err == nil {
		r.NoError(sync.End(ctx), "ending non-nil sync")
	}
	r.ErrorIs(err, item.ErrSyncAlreadyStarted)
	r.Nil(sync)
	r.Equal(int32(1), db.Stat().AcquiredConns(), "number of acquired conns after unsuccessful sync start", "1 is our lock")
}

func TestSynchronizer_SyncEnd(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	ctx := t.Context()

	syncer := New(pkgslog.DiscardLogger, db)

	sync, err := syncer.StartSync(ctx)
	r.NoError(err, "starting sync")
	r.NotNil(sync)
	r.Equal(int32(1), db.Stat().AcquiredConns(), "number of acquired conns after sync start")

	r.NoError(sync.End(ctx), "ending sync")
	r.Equal(int32(0), db.Stat().AcquiredConns(), "number of acquired conns after sync end")
}
