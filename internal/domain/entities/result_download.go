package entities

import (
	"time"

	"github.com/google/uuid"
)

type ResultDownload struct {
	ID                   uuid.UUID
	ResultID             uuid.UUID
	ClientID             uuid.UUID
	DownloadToken        uuid.UUID
	VerificationCodeHash string
	CodeExpiresAt        *time.Time
	Attempts             int
	MaxAttempts          int
	ExpiresAt            time.Time
	DownloadedAt         *time.Time
	IPAddress            string
	CreatedAt            time.Time
}
