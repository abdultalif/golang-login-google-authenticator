package dto

import "github.com/google/uuid"

type RegisterInput struct{ Name, Email, Password string }

type RegisterOutput struct {
	UserID       uuid.UUID `json:"user_id"`
	Email        string    `json:"email"`
	Secret       string    `json:"totp_secret"`
	OTPAuthURL   string    `json:"otpauth_url"`
	QRCodeBase64 string    `json:"qr_code_base64"`
}

type LoginOutput struct {
	TempToken   string `json:"temp_token"`
	ExpiresIn   int64  `json:"expires_in"`
	Requires2FA bool   `json:"requires_2fa"`
}

type TokenOutput struct {
	TokenType    string `json:"token_type"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}
