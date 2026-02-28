package entities

import (
	"time"

	"github.com/google/uuid"
)

type ClientStatus string

const (
	ClientStatusPending   ClientStatus = "pending"
	ClientStatusVerified  ClientStatus = "verified"
	ClientStatusSuspended ClientStatus = "suspended"
)

type Client struct {
	ID                    uuid.UUID
	FullName              string
	PhoneNumberEncrypted  []byte
	PhoneNumberHash       string
	DateOfBirth           time.Time
	GovernmentIDEncrypted []byte
	Email                 string
	WhatsAppVerified      bool
	WhatsAppOptedInAt     *time.Time
	Status                ClientStatus
	CreatedAt             time.Time
	UpdatedAt             time.Time
}
