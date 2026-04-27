




package events



const (
	TopicUserRegistered = "user.registered"
	TopicPromoCreated   = "promo.created"
)



type UserRegistered struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	RegisteredAt int64  `json:"registered_at"` 
}




type PromoCreated struct {
	PromoID         string `json:"promo_id"`
	OwnerID         string `json:"owner_id"`
	Code            string `json:"code"`
	DiscountPercent int32  `json:"discount_percent"`
	CreatedAt       int64  `json:"created_at"`
}
