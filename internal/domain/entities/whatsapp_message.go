package entities

import (
	"time"

	"github.com/google/uuid"
)

type WATemplateType string

const (
	WATemplateVerificationOptIn  WATemplateType = "verification_optin"
	WATemplateResultNotification WATemplateType = "result_notification"
	WATemplateDownloadCode       WATemplateType = "download_code"
)

type WAMessageStatus string

const (
	WAMessageStatusQueued    WAMessageStatus = "queued"
	WAMessageStatusSent      WAMessageStatus = "sent"
	WAMessageStatusDelivered WAMessageStatus = "delivered"
	WAMessageStatusRead      WAMessageStatus = "read"
	WAMessageStatusFailed    WAMessageStatus = "failed"
)

type WhatsAppMessage struct {
	ID           uuid.UUID
	ClientID     uuid.UUID
	ResultID     *uuid.UUID
	MessageSID   string
	TemplateType WATemplateType
	Status       WAMessageStatus
	ErrorCode    string
	ErrorMessage string
	SentAt       *time.Time
	DeliveredAt  *time.Time
	ReadAt       *time.Time
	Cost         float64
	CreatedAt    time.Time
}
