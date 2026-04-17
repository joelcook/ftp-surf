package store

import (
	"context"
	"database/sql"
)

// Execer is satisfied by *sql.DB and *sql.Tx. Lets upserts work in or out of a transaction.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}
