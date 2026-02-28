package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/responses"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	requestID, _ := c.Locals("request_id").(string)

	var domainErr *domainerrors.DomainError
	if errors.As(err, &domainErr) {
		return c.Status(domainErr.HTTPStatus).JSON(responses.ErrorResponse{
			Success:   false,
			Code:      domainErr.Code,
			Message:   domainErr.Message,
			RequestID: requestID,
		})
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(responses.ErrorResponse{
			Success:   false,
			Code:      "HTTP_ERROR",
			Message:   fiberErr.Message,
			RequestID: requestID,
		})
	}

	log.Error().
		Err(err).
		Str("request_id", requestID).
		Str("method", c.Method()).
		Str("path", c.Path()).
		Msg("unhandled error")

	return c.Status(fiber.StatusInternalServerError).JSON(responses.ErrorResponse{
		Success:   false,
		Code:      "INTERNAL_ERROR",
		Message:   "an unexpected error occurred",
		RequestID: requestID,
	})
}
