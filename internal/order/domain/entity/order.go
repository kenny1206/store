package entity

import "store/internal/order/domain/primitive"

type Order struct {
	ID       uint  `json:"id"`
	State    int32 `json:"state"`
	Payment  primitive.Payment
	Shipment primitive.Shipment
	Items    []*OrderItem
}

type OrderItem struct {
	ID          uint                 `json:"id"`
	OrderID     uint                 `json:"order_id"`
	Inventories *primitive.Inventory `json:"inventories"`
}
