package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNoop = errors.New("no-op")
)

type NoopAcquireDB struct {
	DB
}

func (d NoopAcquireDB) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	return nil, ErrNoop
}
