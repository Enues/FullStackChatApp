package database

import (
	"chatApp/config"
	"database/sql"
	"log"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB = nil
var mutex sync.Mutex

func createDBConnection() {
	var err error
	db, err = sql.Open("postgres", config.Dsn)

	if err != nil {
		log.Printf("failed to open connection with the database: %v", err)
		db = nil
		return
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err = db.Ping(); err != nil {
		log.Printf("failed to connect to the database: %v", err)
		db.Close()
		db = nil
		return
	}
}

func GetDBConnection() *sql.DB {
	mutex.Lock()
	if db == nil {
		createDBConnection()
	}
	mutex.Unlock()

	return db
}
