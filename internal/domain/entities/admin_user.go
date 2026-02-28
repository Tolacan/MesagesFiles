package entities

import (
	"time"

	"github.com/google/uuid"
)

type AdminRole string

const (
	AdminRoleSuperAdmin   AdminRole = "superadmin"
	AdminRoleChemist      AdminRole = "chemist"
	AdminRoleReceptionist AdminRole = "receptionist"
)

type AdminUser struct {
	ID            uuid.UUID
	FullName      string
	Email         string
	PasswordHash  string
	Role          AdminRole
	LicenseNumber string
	MFASecret     string
	MFAEnabled    bool
	IsActive      bool
	LastLoginAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
