package utils

import (
	"context"
	"database/sql"

	"templateweb/internal/infrastructure/postgres"
)

type dbCtxKey string

const (
	ctxUsingTxWrapper dbCtxKey = "ctx-using-tx-wrapper"
)

type SQLTxWrapper struct {
	db *postgres.SQLDB
}

func NewSQLTxWrapper(db *postgres.SQLDB) *SQLTxWrapper {
	return &SQLTxWrapper{db: db}
}

// UsingTransaction wraps this operation in a SQL transaction context. If any of the DB operations fails,
// then all DB operations also fails.
func (w *SQLTxWrapper) UsingTransaction(ctx context.Context, txFunc func(tx *sql.Tx) error) error {
	dbCtx := context.WithValue(ctx, ctxUsingTxWrapper, "true")
	tx, err := w.db.BeginTx(dbCtx, &sql.TxOptions{})
	if err != nil {
		return err
	}

	var txErr error
	defer func() {
		if txErr != nil {
			tx.Rollback()
		}
	}()

	txErr = txFunc(tx)
	if txErr != nil {
		return txErr
	}

	return tx.Commit()
}
