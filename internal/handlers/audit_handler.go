package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type AuditHandler struct {
	auditService *services.AuditService
}

func NewAuditHandler(auditService *services.AuditService) *AuditHandler {
	return &AuditHandler{auditService: auditService}
}

func (h *AuditHandler) List(c *fiber.Ctx) error {
	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		return err
	}

	perPage, err := parsePositiveIntQuery(c, "per_page", 20)
	if err != nil {
		return err
	}

	items, total, err := h.auditService.List(c.UserContext(), services.ListAuditLogsInput{
		UserID:     c.Query("user_id"),
		Action:     c.Query("action"),
		EntityType: c.Query("entity_type"),
		From:       c.Query("from"),
		To:         c.Query("to"),
		Page:       page,
		PerPage:    perPage,
	})
	if err != nil {
		return err
	}

	data := make([]responses.AuditLogResponse, 0, len(items))
	for _, item := range items {
		data = append(data, toAuditLogResponse(item))
	}

	totalPages := 0
	if perPage > 0 && total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return c.JSON(responses.PaginatedResponse[responses.AuditLogResponse]{
		Success:    true,
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
		RequestID:  requestIDFromContext(c),
	})
}

func toAuditLogResponse(item *services.AuditLogView) responses.AuditLogResponse {
	var entityID *string
	if item.EntityID != nil {
		value := item.EntityID.String()
		entityID = &value
	}

	return responses.AuditLogResponse{
		ID:         item.ID.String(),
		UserID:     item.UserID.String(),
		UserType:   item.UserType,
		Action:     item.Action,
		EntityType: item.EntityType,
		EntityID:   entityID,
		IPAddress:  item.IPAddress,
		UserAgent:  item.UserAgent,
		Details:    item.Details,
		CreatedAt:  item.CreatedAt,
	}
}
