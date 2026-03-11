package services

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

const (
	auditUserTypeAdmin  = "admin"
	auditUserTypeSystem = "system"
)

type AuditActor struct {
	UserID    uuid.UUID
	UserType  string
	IPAddress string
	UserAgent string
}

func (a AuditActor) normalizedUserType() string {
	switch strings.ToLower(strings.TrimSpace(a.UserType)) {
	case auditUserTypeSystem:
		return auditUserTypeSystem
	default:
		return auditUserTypeAdmin
	}
}

func safeAuditLog(
	ctx context.Context,
	audit *AuditService,
	actor AuditActor,
	action, entityType string,
	entityID *uuid.UUID,
	details map[string]any,
) {
	if audit == nil {
		return
	}

	if err := audit.Log(ctx, AuditLogInput{
		UserID:     actor.UserID,
		UserType:   actor.normalizedUserType(),
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		IPAddress:  strings.TrimSpace(actor.IPAddress),
		UserAgent:  strings.TrimSpace(actor.UserAgent),
		Details:    details,
	}); err != nil {
		log.Warn().
			Err(err).
			Str("action", action).
			Str("entity_type", entityType).
			Msg("failed to persist audit log")
	}
}
