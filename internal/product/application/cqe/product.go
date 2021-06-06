package cqe

import "store/library/app/application/cqe"

type Inventory struct {
	VariantID int64 `json:"variant_id"`
	Quantity  int32 `json:"quantity"`
}

type AllocateInventoryCommand struct {
	Inventories []*Inventory `json:"inventories"`
	cqe.XIDField
}
