package database

import (
	"chatApp/config"
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/lib/pq"
)

var db *sql.DB = nil
var mutex sync.Mutex

func createDBConnection() {
	var err error
	db, err = sql.Open("postgres", config.Dsn)

	if err != nil {
		fmt.Println("failed to open connection with the database")
		db = nil
		return
	}

	if err = db.Ping(); err != nil {
		fmt.Println("failed to connect to the database")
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
