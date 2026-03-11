package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	twilioclient "github.com/twilio/twilio-go/client"
)

func TwilioSignatureValidation(authToken string, skip bool) fiber.Handler {
	validator := twilioclient.NewRequestValidator(strings.TrimSpace(authToken))

	return func(c *fiber.Ctx) error {
		if skip || strings.TrimSpace(authToken) == "" {
			return c.Next()
		}

		signature := strings.TrimSpace(c.Get("X-Twilio-Signature"))
		if signature == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing X-Twilio-Signature header")
		}

		params := make(map[string]string)
		c.Request().PostArgs().VisitAll(func(key, value []byte) {
			params[string(key)] = string(value)
		})

		if !validator.Validate(buildTwilioRequestURL(c), params, signature) {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid Twilio signature")
		}

		return c.Next()
	}
}

func buildTwilioRequestURL(c *fiber.Ctx) string {
	scheme := strings.TrimSpace(c.Get("X-Forwarded-Proto"))
	if scheme == "" {
		scheme = c.Protocol()
	}

	host := strings.TrimSpace(c.Get("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(c.Get("Host"))
	}
	if host == "" {
		host = c.Hostname()
	}

	return scheme + "://" + host + c.OriginalURL()
}
