package database

import (
	"context"
	"database/sql"
	"log"
	"pocDB/internal/pkg/dbutil"
)

const (
	querySelectExemplo = "SELECT sku FROM product_data WHERE sku = ?"
)

type ExemploRepository struct {
	db *sql.DB
}

func NewExemploRepository(db *sql.DB) *ExemploRepository {
	return &ExemploRepository{db: db}
}

func (r *ExemploRepository) GetExemplo(ctx context.Context) {
	var sku string
	err := dbutil.QueryRowContext(ctx, r.db, querySelectExemplo, "AAAA11880").Scan(&sku)
	if err != nil {
		log.Fatalf("%v", err)
	}
	log.Println(sku)
}
