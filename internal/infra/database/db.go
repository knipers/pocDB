package database

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

const (
	connectionAsString = "%s:%s@tcp(%s)/%s?charset=utf8&parseTime=true"

	host         = ""
	databaseName = ""
	user         = ""
	password     = ""
)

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
