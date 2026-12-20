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
	t          *testing.T
	origDBConn *pgx.Conn
}

func randomTestDBName() string {
	i1 := rand.Uint64()
	i2 := rand.Uint64()
	id := make([]byte, 16)
	binary.LittleEndian.PutUint64(id[:8], i1)
	binary.LittleEndian.PutUint64(id[8:], i2)
	return "test_" + hex.EncodeToString(id)
}

func NewTestDB(t *testing.T) TestDB {
	t.Helper()
	r := require.New(t)

	connstr, ok := os.LookupEnv("TEST_DB_CONNSTR")
	r.Equal(ok, true, "TEST_DB_CONNSTR is not set for integration test")
	cfg, err := pgxpool.ParseConfig(connstr)
	r.NoError(err, "parsing connstr")

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	origDBConn, err := pgx.ConnectConfig(ctx, cfg.ConnConfig)
	r.NoError(err, "initializing connection with db")

	testDBName := randomTestDBName()
	createTestDBSQL := fmt.Sprintf(`CREATE DATABASE %s TEMPLATE %s;`, testDBName, cfg.ConnConfig.Database)
	_, err = origDBConn.Exec(ctx, createTestDBSQL)
	r.NoError(err, "creating test db with %q as template")

	cfg.ConnConfig.Database = testDBName

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	r.NoErrorf(err, "initializing db pool with newly created test db %q", cfg.ConnConfig.Database)

	return TestDB{
		Pool:       pool,
		t:          t,
		origDBConn: origDBConn,
	}
}

// TODO move it to t.Cleanup
func (d TestDB) Close() {
	d.t.Helper()
	r := require.New(d.t)

	d.Pool.Close()

	ctx, cancel := context.WithTimeout(d.t.Context(), time.Second*5)
	defer cancel()

	dropTestDBSQL := fmt.Sprintf(`DROP DATABASE %s`, d.Config().ConnConfig.Database)
	_, err := d.origDBConn.Exec(ctx, dropTestDBSQL)
	r.NoErrorf(err, "deleting test database %q", d.Config().ConnConfig.Database)

	r.NoError(d.origDBConn.Close(ctx), "closing original db connection")
}

// This method exists in order to use TestDB in interfaces that require this
// method
func (d TestDB) Release() {

}

// func (d testDB) addUser(name string, imageURL string, balance int64) int64 {
// 	d.t.Helper()
//
// 	ctx, cancel := context.WithTimeout(d.t.Context(), time.Second*5)
// 	defer cancel()
//
// 	var id int64
// 	const insertSQL = `
// 		INSERT INTO users(name, image_url, balance)
// 		VALUES ($1, $2, $3)
// 		RETURNING id;
// 	`
// 	err := d.QueryRow(ctx, insertSQL, name, imageURL, balance).Scan(&id)
// 	if err != nil {
// 		d.t.Fatalf("error while inserting user: %v", err)
// 	}
//
// 	return id
// }
//
// func (d testDB) addItem(name string) int64 {
// 	d.t.Helper()
//
// 	ctx, cancel := context.WithTimeout(d.t.Context(), time.Second*5)
// 	defer cancel()
//
// 	var id int64
// 	const insertSQL = `
// 		INSERT INTO items(name)
// 		VALUES ($1)
// 		RETURNING id
// 	`
// 	err := d.QueryRow(ctx, insertSQL, name).Scan(&id)
// 	if err != nil {
// 		d.t.Fatalf("error while inserting item: %v", err)
// 	}
//
// 	return id
// }
//
// func (d testDB) addUserItem(userID int64, itemID int64, attachedPrice int64, status user.ItemStatus) int64 {
// 	d.t.Helper()
//
// 	ctx, cancel := context.WithTimeout(d.t.Context(), time.Second*5)
// 	defer cancel()
//
// 	var id int64
// 	const insertSQL = `
// 		INSERT INTO users_items(
// 			user_id,
// 			item_id,
// 			attached_price,
// 			status_id
// 		)
// 		SELECT $1, $2, $3, s.id
// 		FROM users_items_statuses AS s
// 		WHERE s.code = $4
// 		RETURNING id
// 	`
// 	err := d.QueryRow(ctx, insertSQL, userID, itemID, attachedPrice, status).Scan(&id)
// 	if err != nil {
// 		d.t.Fatalf("error while inserting item: %v", err)
// 	}
//
// 	return id
// }
