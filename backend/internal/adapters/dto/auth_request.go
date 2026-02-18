package dto

type RegisterRequest struct {
	Username        string `json:"username"         validate:"required,min=3,max=50"`
	Password        string `json:"password"         validate:"required,min=6,max=100"`
	ConfirmPassword string `json:"confirmPassword"  validate:"required"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}
