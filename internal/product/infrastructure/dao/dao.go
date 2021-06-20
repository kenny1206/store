package dao

import (
	"store/library/app/infrastructure/sql"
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

