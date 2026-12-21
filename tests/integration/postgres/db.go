package postgres

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

type TestDB struct {
	*pgxpool.Pool
	t             *testing.T
	serviceDBConn *pgx.Conn
}

func NewTestDB(t *testing.T) TestDB {
	t.Helper()

	r := require.New(t)

	connstr, ok := os.LookupEnv("TEST_PG_CONNSTR")
	r.True(ok, "TEST_PG_CONNSTR is not set for integration test")
	cfg, err := pgxpool.ParseConfig(connstr)
	r.NoError(err, "parsing connstr")

	baseDB, ok := os.LookupEnv("TEST_PG_BASE_DB")
	r.True(ok, "TEST_PG_BASE_DB is not set for integration test")

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	serviceDBConn, err := pgx.ConnectConfig(ctx, cfg.ConnConfig)
	r.NoError(err, "initializing connection with db")

	testDBName := randomTestDBName()
	createTestDBSQL := fmt.Sprintf(`CREATE DATABASE %s TEMPLATE %s;`, pgx.Identifier{testDBName}.Sanitize(), pgx.Identifier{baseDB}.Sanitize())
	_, err = serviceDBConn.Exec(ctx, createTestDBSQL)
	r.NoErrorf(err, "creating test db with %q as template", baseDB)

	cfg.ConnConfig.Database = testDBName

	testDBPool, err := pgxpool.NewWithConfig(ctx, cfg)
	r.NoErrorf(err, "initializing db pool with newly created test db %q", cfg.ConnConfig.Database)

	testDB := TestDB{
		Pool:          testDBPool,
		t:             t,
		serviceDBConn: serviceDBConn,
	}
	t.Cleanup(func() { testDB.Close() })

	return testDB
}

func (d TestDB) Close() {
	d.t.Helper()

	r := require.New(d.t)

	d.Pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	dropTestDBSQL := fmt.Sprintf(`DROP DATABASE %s WITH (FORCE)`, pgx.Identifier{d.Config().ConnConfig.Database}.Sanitize())
	_, err := d.serviceDBConn.Exec(ctx, dropTestDBSQL)
	r.NoErrorf(err, "deleting test database %q", d.Config().ConnConfig.Database)

	r.NoError(d.serviceDBConn.Close(ctx), "closing original db connection")
}

// This method exists in order to use TestDB in interfaces that require this
// method
func (d TestDB) Release() {}

func randomTestDBName() string {
	i1 := rand.Uint64()
	i2 := rand.Uint64()
	id := make([]byte, 16)
	binary.LittleEndian.PutUint64(id[:8], i1)
	binary.LittleEndian.PutUint64(id[8:], i2)
	return "test_" + hex.EncodeToString(id)
}
