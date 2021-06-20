package model

type Variant struct {
	ID        uint  `json:"id"`
	ProductID uint  `json:"product_id"`
	Stock     int32 `json:"stock"`
}
