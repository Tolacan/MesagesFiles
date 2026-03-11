package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type AuditLogInput struct {
	UserID     uuid.UUID
	UserType   string
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	IPAddress  string
	UserAgent  string
	Details    map[string]any
}

type ListAuditLogsInput struct {
	UserID     string
	Action     string
	EntityType string
	From       string
	To         string
	Page       int
	PerPage    int
}

type AuditLogView struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	UserType   string
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	IPAddress  string
	UserAgent  string
	Details    map[string]any
	CreatedAt  time.Time
}

type AuditService struct {
	auditRepo ports.AuditLogRepository
}

func NewAuditService(auditRepo ports.AuditLogRepository) *AuditService {
	return &AuditService{auditRepo: auditRepo}
}

func (s *AuditService) Log(ctx context.Context, input AuditLogInput) error {
	action := strings.TrimSpace(input.Action)
	if action == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "action is required", 400)
	}

	entityType := strings.TrimSpace(input.EntityType)
	if entityType == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "entity_type is required", 400)
	}

	userType := strings.ToLower(strings.TrimSpace(input.UserType))
	if userType == "" {
		userType = auditUserTypeAdmin
	}
	if userType != auditUserTypeAdmin && userType != auditUserTypeSystem {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "user_type is invalid", 400)
	}

	entry := &entities.AuditLog{
		ID:         uuid.New(),
		UserID:     input.UserID,
		UserType:   userType,
		Action:     action,
		EntityType: entityType,
		EntityID:   input.EntityID,
		IPAddress:  strings.TrimSpace(input.IPAddress),
		UserAgent:  strings.TrimSpace(input.UserAgent),
		Details:    input.Details,
		CreatedAt:  time.Now().UTC(),
	}
	if entry.Details == nil {
		entry.Details = map[string]any{}
	}

	return s.auditRepo.Create(ctx, entry)
}

func (s *AuditService) List(ctx context.Context, input ListAuditLogsInput) ([]*AuditLogView, int64, error) {
	filter, pagination, err := normalizeAuditListInput(input)
	if err != nil {
		return nil, 0, err
	}

	logs, total, err := s.auditRepo.List(ctx, filter, pagination)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*AuditLogView, 0, len(logs))
	for _, entry := range logs {
		items = append(items, &AuditLogView{
			ID:         entry.ID,
			UserID:     entry.UserID,
			UserType:   entry.UserType,
			Action:     entry.Action,
			EntityType: entry.EntityType,
			EntityID:   entry.EntityID,
			IPAddress:  entry.IPAddress,
			UserAgent:  entry.UserAgent,
			Details:    entry.Details,
			CreatedAt:  entry.CreatedAt,
		})
	}

	return items, total, nil
}

func normalizeAuditListInput(input ListAuditLogsInput) (ports.AuditLogFilter, ports.Pagination, error) {
	filter := ports.AuditLogFilter{
		Action:     strings.TrimSpace(input.Action),
		EntityType: strings.TrimSpace(input.EntityType),
	}

	if strings.TrimSpace(input.UserID) != "" {
		userID, err := uuid.Parse(strings.TrimSpace(input.UserID))
		if err != nil {
			return ports.AuditLogFilter{}, ports.Pagination{}, domainerrors.NewDomainError("VALIDATION_ERROR", "user_id must be a valid UUID", 400)
		}
		filter.UserID = &userID
	}

	from, err := parseAuditDateTime(input.From, false)
	if err != nil {
		return ports.AuditLogFilter{}, ports.Pagination{}, err
	}
	to, err := parseAuditDateTime(input.To, true)
	if err != nil {
		return ports.AuditLogFilter{}, ports.Pagination{}, err
	}
	filter.From = from
	filter.To = to
	if from != nil && to != nil && from.After(*to) {
		return ports.AuditLogFilter{}, ports.Pagination{}, domainerrors.NewDomainError("VALIDATION_ERROR", "from must be earlier than to", 400)
	}

	page := input.Page
	if page <= 0 {
		page = 1
	}

	perPage := input.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}

	return filter, ports.Pagination{Page: page, PerPage: perPage}, nil
}

func parseAuditDateTime(value string, endOfDay bool) (*time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}

	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		utc := parsed.UTC()
		return &utc, nil
	}

	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "date filters must use RFC3339 or YYYY-MM-DD", 400)
	}
	parsed = parsed.UTC()
	if endOfDay {
		parsed = parsed.Add(24*time.Hour - time.Nanosecond)
	}
	return &parsed, nil
}
