package entities

import (
	"time"

	"github.com/google/uuid"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
)

type ResultStatus string

const (
	ResultStatusDraft     ResultStatus = "draft"
	ResultStatusVerified  ResultStatus = "verified"
	ResultStatusPublished ResultStatus = "published"
	ResultStatusDelivered ResultStatus = "delivered"
)

type Result struct {
	ID           uuid.UUID
	OrderID      uuid.UUID
	ClientID     uuid.UUID
	UploadedBy   uuid.UUID
	FilePath     string
	FileChecksum string
	VerifiedBy   *uuid.UUID
	Status       ResultStatus
	UploadedAt   time.Time
	VerifiedAt   *time.Time
	PublishedAt  *time.Time
	DeliveredAt  *time.Time
}

func (r *Result) CanBeVerifiedBy(chemistID uuid.UUID) error {
	if r.Status != ResultStatusDraft {
		return domainerrors.ErrResultNotInDraft
	}
	if r.UploadedBy == chemistID {
		return domainerrors.ErrCannotVerifyOwnResult
	}
	return nil
}
