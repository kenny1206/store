package repository

import (
	"store/internal/product/infrastructure/dao"
)

type Repository struct {
	d *dao.Dao
}

func New(d *dao.Dao) (*Repository, error) {
	repo := &Repository{
		d: d,
	}
	return repo, nil
}
