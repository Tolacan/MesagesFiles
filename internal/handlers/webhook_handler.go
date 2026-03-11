package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type WebhookHandler struct {
	notificationService *services.NotificationService
}

func NewWebhookHandler(notificationService *services.NotificationService) *WebhookHandler {
	return &WebhookHandler{notificationService: notificationService}
}

func (h *WebhookHandler) Status(c *fiber.Ctx) error {
	req := requests.TwilioStatusWebhookRequest{
		MessageSID:    c.FormValue("MessageSid"),
		MessageStatus: c.FormValue("MessageStatus"),
		ErrorCode:     c.FormValue("ErrorCode"),
		ErrorMessage:  c.FormValue("ErrorMessage"),
	}

	if strings.TrimSpace(req.MessageSID) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "MessageSid is required", fiber.StatusBadRequest)
	}

	if err := h.notificationService.HandleStatusUpdate(
		c.UserContext(),
		req.MessageSID,
		req.MessageStatus,
		req.ErrorCode,
		req.ErrorMessage,
	); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *WebhookHandler) Incoming(c *fiber.Ctx) error {
	req := requests.TwilioIncomingWebhookRequest{
		MessageSID: c.FormValue("MessageSid"),
		From:       c.FormValue("From"),
		Body:       c.FormValue("Body"),
	}

	if strings.TrimSpace(req.From) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "From is required", fiber.StatusBadRequest)
	}

	result, err := h.notificationService.HandleIncomingOptIn(c.UserContext(), req.From, req.Body)
	if err != nil {
		return err
	}

	payload, err := responses.NewTwiMLMessageResponse(result.Message).XML()
	if err != nil {
		return err
	}

	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationXMLCharsetUTF8)
	return c.Send(payload)
}
