package responses

import "time"

type DownloadInitResponse struct {
	Token                string     `json:"token"`
	VerificationRequired bool       `json:"verification_required"`
	ExpiresAt            time.Time  `json:"expires_at"`
	CodeExpiresAt        *time.Time `json:"code_expires_at,omitempty"`
	DebugCode            string     `json:"debug_code,omitempty"`
}

type DownloadVerifyResponse struct {
	DownloadURL string    `json:"download_url"`
	ExpiresAt   time.Time `json:"expires_at"`
}
