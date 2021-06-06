package primitive

type Shipment struct {
	OrderItemID    uint   `json:"order_item_id"`
	Method         int32  `json:"method"`
	TrackingNumber string `json:"tracking_number"`
	State          int32  `json:"state"`
}
