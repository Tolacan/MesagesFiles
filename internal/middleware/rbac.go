package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
)

func RequireRoles(roles ...entities.AdminRole) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[string(role)] = struct{}{}
	}

	return func(c *fiber.Ctx) error {
		userRole, _ := c.Locals("user_role").(string)
		if _, ok := allowed[userRole]; !ok {
			return domainerrors.NewDomainError("FORBIDDEN", "insufficient permissions", fiber.StatusForbidden)
		}

		return c.Next()
	}
}
