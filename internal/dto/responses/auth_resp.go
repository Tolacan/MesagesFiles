package responses

import "time"

type AuthUserResponse struct {
	ID            string     `json:"id"`
	FullName      string     `json:"full_name"`
	Email         string     `json:"email"`
	Role          string     `json:"role"`
	LicenseNumber string     `json:"license_number,omitempty"`
	MFAEnabled    bool       `json:"mfa_enabled"`
	IsActive      bool       `json:"is_active"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
}

type AuthTokensResponse struct {
	TokenType        string    `json:"token_type"`
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

type AuthResponse struct {
	User   AuthUserResponse   `json:"user"`
	Tokens AuthTokensResponse `json:"tokens"`
}
