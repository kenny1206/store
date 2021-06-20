package entity

import (
	"errors"
	"fmt"
	"store/internal/order/domain/primitive"
)

type Variant struct {
	ID        uint  `json:"id"`
	ProductID uint  `json:"product_id"`
	Stock     int32 `json:"stock"`
}

func (v *Variant) Allocate(stock int32) error {
	if v.Stock < stock {
		return errors.New(fmt.Sprintf("insufficient stock of variant:%d, available: %d, need: %d", v.ID, v.Stock, stock))
	}
	v.Stock -= stock
	return nil
}

func VariantsFromInventories(is []*primitive.Inventory) []*Variant {
	var vs = make([]*Variant, len(is))
	for i, inv := range is {
		v := &Variant{
			ID:    inv.VariantID,
			Stock: 0,
		}
		vs[i] = v
	}
	return vs
}
