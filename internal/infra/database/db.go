package database

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

const (
	connectionAsString = "%s:%s@tcp(%s)/%s?charset=utf8&parseTime=true"

	host         = "localhost:6612"
	databaseName = "db"
	user         = "root"
	password     = ""
)

type QueryExecutor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

func NewDB() (*sql.DB, error) {
	connectionFormatted := fmt.Sprintf(connectionAsString, user, password, host, databaseName)

	db, err := sql.Open("mysql", connectionFormatted)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Error pinging database: %v", err)
		return nil, err
	}

	return db, nil
}

type txContextKey struct{}

var txKey = txContextKey{}

func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey, tx)
}

func TxFromContext(ctx context.Context) (*sql.Tx, bool) {
	v := ctx.Value(txKey)
	if v == nil {
		return nil, false
	}
	tx, ok := v.(*sql.Tx)
	return tx, ok && tx != nil
}

func GetExec(ctx context.Context, db *sql.DB) QueryExecutor {
	if tx, ok := TxFromContext(ctx); ok {
		return tx
	}
	return db
}

func ExecContext(ctx context.Context, db *sql.DB, query string, args ...interface{}) (sql.Result, error) {
	e := GetExec(ctx, db)
	return e.ExecContext(ctx, query, args...)
}

func QueryContext(ctx context.Context, db *sql.DB, query string, args ...interface{}) (*sql.Rows, error) {
	e := GetExec(ctx, db)
	return e.QueryContext(ctx, query, args...)
}

func QueryRowContext(ctx context.Context, db *sql.DB, query string, args ...interface{}) *sql.Row {
	e := GetExec(ctx, db)
	return e.QueryRowContext(ctx, query, args...)
}

func PrepareContext(ctx context.Context, db *sql.DB, query string) (*sql.Stmt, error) {
	e := GetExec(ctx, db)
	return e.PrepareContext(ctx, query)
}
