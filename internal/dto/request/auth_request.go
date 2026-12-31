package request

type SignupRequest struct {
	Phone    string `form:"phone" binding:"required,phone"`
	Password string `form:"password" binding:"required,strong_password"`
	Language string `form:"language" binding:"omitempty,oneof=vi en"`
}

type UpdateMeRequest struct {
	Language string `json:"language" form:"language" binding:"required,oneof=vi en"`
}

type LoginRequest struct {
	Phone    string `form:"phone" binding:"required,phone"`
	Password string `form:"password" binding:"required"`
}

type GoogleClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}
