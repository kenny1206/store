package primitive

type Payment struct {
	OrderItemID uint  `json:"order_item_id"`
	Method      int32 `json:"method"`
	State       int32 `json:"state"`
}
