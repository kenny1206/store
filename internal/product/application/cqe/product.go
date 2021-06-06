package cqe

import "store/library/app/application/cqe"

type Variant struct {
	ID       int64 `json:"id"`
	Quantity int32 `json:"quantity"`
}

type AllocateInventoryCommand struct {
	Variants []*Variant `json:"variants"`
	cqe.XIDField
}
