package entities

import (
	"time"

	"github.com/google/uuid"
)

type ServiceCatalog struct {
	ID               uuid.UUID
	Name             string
	Description      string
	Category         string
	SampleType       string
	TurnaroundHours  int
	Price            float64
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
