package db

import (
	"database/sql"
	"os"
	"strconv"
	"time"
)

type Store struct {
	path    string
	timeout time.Duration
	conn    *sql.DB
}

func Open() (*Store, error) {
	path := os.Getenv("NOTES_DB_PATH")
	if path == "" {
		path = "notes.db"
	}
	timeout := 5 * time.Second
	if v := os.Getenv("NOTES_DB_TIMEOUT_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return nil, err
		}
		timeout = time.Duration(ms) * time.Millisecond
	}
	return &Store{path: path, timeout: timeout}, nil
}
