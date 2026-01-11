package user

import "github.com/Wafer233/WaferAI/handler"

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	handler.Response
	Token string `json:"token,omitempty"`
}

// binding:"required 必须传入
type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Captcha  string `json:"captcha"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	handler.Response
	Token string `json:"token,omitempty"`
}

type CaptchaRequest struct {
	Email string `json:"email" binding:"required"`
}

type CaptchaResponse struct {
	handler.Response
}
