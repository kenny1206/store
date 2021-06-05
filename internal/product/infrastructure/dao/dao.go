package dao

import (
	"store/library/database/sql"
)

type Dao struct {
	db *sql.DB
}

func New(db *sql.DB) (*Dao, error) {
	d := &Dao{
		db: db,
	}
	return d, nil
}
