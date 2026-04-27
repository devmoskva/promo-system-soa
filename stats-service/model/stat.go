package model

import "time"


type UserStat struct {
	UserID       string
	PromoCount   int32
	RegisteredAt time.Time
}




type PromoStat struct {
	PromoID   string
	OwnerID   string
	Views     int32
	Uses      int32
	CreatedAt time.Time
}
