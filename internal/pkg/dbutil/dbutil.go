package dbutil

import (
	"context"
	"database/sql"
)

type QueryExecutor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

type txContextKey struct{}

var txKey = txContextKey{}

func withTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey, tx)
}

func txFromContext(ctx context.Context) (*sql.Tx, bool) {
	v := ctx.Value(txKey)
	if v == nil {
		return nil, false
	}
	tx, ok := v.(*sql.Tx)
	return tx, ok && tx != nil
}

func getExec(ctx context.Context, db *sql.DB) QueryExecutor {
	if tx, ok := txFromContext(ctx); ok {
		return tx
	}
	return db
}

func ExecContext(ctx context.Context, db *sql.DB, query string, args ...interface{}) (sql.Result, error) {
	e := getExec(ctx, db)
	return e.ExecContext(ctx, query, args...)
}

func QueryContext(ctx context.Context, db *sql.DB, query string, args ...interface{}) (*sql.Rows, error) {
	e := getExec(ctx, db)
	return e.QueryContext(ctx, query, args...)
}

func QueryRowContext(ctx context.Context, db *sql.DB, query string, args ...interface{}) *sql.Row {
	e := getExec(ctx, db)
	return e.QueryRowContext(ctx, query, args...)
}

func PrepareContext(ctx context.Context, db *sql.DB, query string) (*sql.Stmt, error) {
	e := getExec(ctx, db)
	return e.PrepareContext(ctx, query)
}
