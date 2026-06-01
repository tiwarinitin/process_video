package db

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgconn"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var counts int64

func openDB(dsn string) (*sql.DB, error) {

	// Open a database connection using the provided DSN (Data Source Name)
	db, err := sql.Open("pgx", dsn)

	if err != nil {
		return nil, err
	}

	err = db.Ping()

	if err != nil {
		return nil, err
	}

	return db, nil
}

func InitDB(dsn string) (*sql.DB, error) {

	for {
		connection, err := openDB(dsn)
		log.Printf("%s is the dsn string \n", dsn)

		if err != nil {
			log.Println("Postgress not yet ready...")
			counts++
		} else {
			log.Println("Connected to postgress...")
			return connection, nil
		}

		if counts > 10 {
			log.Println(err)
			return nil, err
		}

		log.Println("Backing off for 2 seconds....")
		time.Sleep(2 * time.Second)
		continue
	}

}
