package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/miguelkapicius/crud-go/api"
)

const createTableUsers = `
CREATE TABLE IF NOT EXISTS users (
	id UUID PRIMARY KEY,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	biography TEXT
)`

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {

	db, err := sql.Open("postgres", "host=localhost port=5432 user=root password=admin123 dbname=users sslmode=disable connect_timeout=5")

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(createTableUsers); err != nil {
		log.Fatal(err)
	}

	handler := api.NewHandler(db)

	s := http.Server{
		Addr:         "127.0.0.1:8080",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	if err := s.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
