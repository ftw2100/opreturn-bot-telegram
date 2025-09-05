package database

import (
  "database/sql"
  _ "modernc.org/sqlite"
)

type DB struct{ *sql.DB }

func Open(path string) (*DB, error) {
  d, err := sql.Open("sqlite", path)
  if err != nil { return nil, err }
  return &DB{d}, nil
}

