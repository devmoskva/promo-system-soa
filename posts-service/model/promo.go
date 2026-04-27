package model

import "time"



type Promo struct {
	ID              string
	OwnerID         string
	Code            string
	Description     string
	DiscountPercent int32
	CreatedAt       time.Time
}
