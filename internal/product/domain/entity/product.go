package entity

import (
	"errors"
	"fmt"
)

type Product struct {
	ID uint `json:"id"`
}

type Variant struct {
	ID    uint  `json:"id"`
	Stock int32 `json:"stock"`
}

func (v *Variant) Allocate(stock int32) error {
	if v.Stock < stock {
		return errors.New(fmt.Sprintf("insufficient stock of variant:%d, available: %d, need: %d", v.ID, v.Stock, stock))
	}
	v.Stock -= stock
	return nil
}
