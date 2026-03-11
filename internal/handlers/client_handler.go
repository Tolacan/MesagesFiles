package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type ClientHandler struct {
	clientService *services.ClientService
	notifier      *services.NotificationService
}

func NewClientHandler(clientService *services.ClientService, notifier *services.NotificationService) *ClientHandler {
	return &ClientHandler{
		clientService: clientService,
		notifier:      notifier,
	}
}

func (h *ClientHandler) Create(c *fiber.Ctx) error {
	var req requests.CreateClientRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	client, err := h.clientService.Create(c.UserContext(), services.CreateClientInput{
		FullName:     req.FullName,
		PhoneNumber:  req.PhoneNumber,
		DateOfBirth:  req.DateOfBirth,
		GovernmentID: req.GovernmentID,
		Email:        req.Email,
		Actor:        actor,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.ClientResponse]{
		Success:   true,
		Data:      toClientResponse(client),
		RequestID: requestIDFromContext(c),
	})
}

func (h *ClientHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseClientID(c.Params("id"))
	if err != nil {
		return err
	}

	client, err := h.clientService.GetByID(c.UserContext(), id)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.ClientResponse]{
		Success:   true,
		Data:      toClientResponse(client),
		RequestID: requestIDFromContext(c),
	})
}

func (h *ClientHandler) List(c *fiber.Ctx) error {
	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		return err
	}

	perPage, err := parsePositiveIntQuery(c, "per_page", 20)
	if err != nil {
		return err
	}

	clients, total, err := h.clientService.List(c.UserContext(), services.ListClientsInput{
		Status:  c.Query("status"),
		Search:  c.Query("search"),
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		return err
	}

	items := make([]responses.ClientResponse, 0, len(clients))
	for _, client := range clients {
		items = append(items, toClientResponse(client))
	}

	totalPages := 0
	if perPage > 0 && total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return c.JSON(responses.PaginatedResponse[responses.ClientResponse]{
		Success:    true,
		Data:       items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
		RequestID:  requestIDFromContext(c),
	})
}

func (h *ClientHandler) Update(c *fiber.Ctx) error {
	id, err := parseClientID(c.Params("id"))
	if err != nil {
		return err
	}

	var req requests.UpdateClientRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	client, err := h.clientService.Update(c.UserContext(), id, services.UpdateClientInput{
		FullName:     req.FullName,
		PhoneNumber:  req.PhoneNumber,
		DateOfBirth:  req.DateOfBirth,
		GovernmentID: req.GovernmentID,
		Email:        req.Email,
		Actor:        actor,
	})
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.ClientResponse]{
		Success:   true,
		Data:      toClientResponse(client),
		RequestID: requestIDFromContext(c),
	})
}

func (h *ClientHandler) Suspend(c *fiber.Ctx) error {
	id, err := parseClientID(c.Params("id"))
	if err != nil {
		return err
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	client, err := h.clientService.Suspend(c.UserContext(), id, actor)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.ClientResponse]{
		Success:   true,
		Data:      toClientResponse(client),
		RequestID: requestIDFromContext(c),
	})
}

func (h *ClientHandler) ResendOptIn(c *fiber.Ctx) error {
	id, err := parseClientID(c.Params("id"))
	if err != nil {
		return err
	}

	if h.notifier == nil {
		return domainerrors.NewDomainError("NOT_IMPLEMENTED", "whatsapp notifications are not configured", fiber.StatusNotImplemented)
	}

	if err := h.notifier.SendOptInRequest(c.UserContext(), id); err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.MessageResponse]{
		Success: true,
		Data: responses.MessageResponse{
			Message: "Opt-in WhatsApp reenviado correctamente",
		},
		RequestID: requestIDFromContext(c),
	})
}

func toClientResponse(client *services.ClientView) responses.ClientResponse {
	dateOfBirth := ""
	if !client.DateOfBirth.IsZero() {
		dateOfBirth = client.DateOfBirth.UTC().Format("2006-01-02")
	}

	return responses.ClientResponse{
		ID:                client.ID.String(),
		FullName:          client.FullName,
		PhoneNumber:       client.PhoneNumber,
		DateOfBirth:       dateOfBirth,
		GovernmentID:      client.GovernmentID,
		Email:             client.Email,
		WhatsAppVerified:  client.WhatsAppVerified,
		WhatsAppOptedInAt: client.WhatsAppOptedInAt,
		Status:            string(client.Status),
		CreatedAt:         client.CreatedAt,
		UpdatedAt:         client.UpdatedAt,
	}
}

func parseClientID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domainerrors.NewDomainError("VALIDATION_ERROR", "id must be a valid UUID", fiber.StatusBadRequest)
	}

	return id, nil
}

func parsePositiveIntQuery(c *fiber.Ctx, key string, defaultValue int) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return defaultValue, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, domainerrors.NewDomainError("VALIDATION_ERROR", key+" must be a positive integer", fiber.StatusBadRequest)
	}

	return value, nil
}
