package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type DownloadHandler struct {
	downloadService *services.DownloadService
}

func NewDownloadHandler(downloadService *services.DownloadService) *DownloadHandler {
	return &DownloadHandler{downloadService: downloadService}
}

func (h *DownloadHandler) Initiate(c *fiber.Ctx) error {
	token, err := parseOrderScopedUUID(c.Params("token"), "token")
	if err != nil {
		return err
	}

	result, err := h.downloadService.Initiate(c.UserContext(), token, c.IP(), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.DownloadInitResponse]{
		Success: true,
		Data: responses.DownloadInitResponse{
			Token:                result.Token.String(),
			VerificationRequired: result.VerificationRequired,
			ExpiresAt:            result.ExpiresAt,
			CodeExpiresAt:        result.CodeExpiresAt,
			DebugCode:            result.DebugCode,
		},
		RequestID: requestIDFromContext(c),
	})
}

func (h *DownloadHandler) Verify(c *fiber.Ctx) error {
	token, err := parseOrderScopedUUID(c.Params("token"), "token")
	if err != nil {
		return err
	}

	var req requests.VerifyDownloadRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}
	if strings.TrimSpace(req.Code) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "code is required", fiber.StatusBadRequest)
	}

	result, err := h.downloadService.Verify(c.UserContext(), token, req.Code, c.IP(), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.DownloadVerifyResponse]{
		Success: true,
		Data: responses.DownloadVerifyResponse{
			DownloadURL: result.DownloadURL,
			ExpiresAt:   result.ExpiresAt,
		},
		RequestID: requestIDFromContext(c),
	})
}
