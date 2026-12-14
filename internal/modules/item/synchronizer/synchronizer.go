package synchronizer

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)

	Acquire(ctx context.Context) (c *pgxpool.Conn, err error)
}

type Synchronizer struct {
	logger *slog.Logger
	db     DB
}

func New(logger *slog.Logger, db DB) *Synchronizer {
	return &Synchronizer{
		logger: logger,
		db:     db,
	}
}
