package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/services"
)

func authenticatedAuditActor(c *fiber.Ctx) (services.AuditActor, error) {
	userID, err := authenticatedUserID(c)
	if err != nil {
		return services.AuditActor{}, err
	}

	return services.AuditActor{
		UserID:    userID,
		UserType:  "admin",
		IPAddress: c.IP(),
		UserAgent: c.Get(fiber.HeaderUserAgent),
	}, nil
}

func parseUUIDParam(raw, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domainerrors.NewDomainError("VALIDATION_ERROR", field+" must be a valid UUID", fiber.StatusBadRequest)
	}

	return id, nil
}
