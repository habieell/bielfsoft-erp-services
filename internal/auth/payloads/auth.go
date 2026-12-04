package payloads

import "github.com/golang-jwt/jwt/v4"

// LoginForm ...
type LoginForm struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RefreshPayload ...
type RefreshPayload struct {
	Sub string `json:"sub"`
	Typ string `json:"typ"`
	jwt.RegisteredClaims
}

// ChangePasswordForm ...
type ChangePasswordForm struct {
	Password        string `json:"password" binding:"required,min=6"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// UpdateActiveStatusForm ...
type UpdateActiveStatusForm struct {
	IsActive *bool `json:"is_active" binding:"required"`
}
