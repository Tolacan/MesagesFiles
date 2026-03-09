package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	jwtutil "github.com/lab-api/lab-api/pkg/jwt"
)

func AuthRequired(jwtManager *jwtutil.Manager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if authHeader == "" {
			return domainerrors.ErrTokenInvalid
		}

		if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			return domainerrors.ErrTokenInvalid
		}

		rawToken := strings.TrimSpace(authHeader[7:])
		claims, err := jwtManager.ValidateAccessToken(rawToken)
		if err != nil {
			return domainerrors.ErrTokenInvalid
		}

		c.Locals("user_id", claims.Subject)
		c.Locals("user_role", claims.Role)

		return c.Next()
	}
}
