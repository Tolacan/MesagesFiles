package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req requests.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	result, err := h.authService.Register(c.UserContext(), services.RegisterInput{
		FullName:      req.FullName,
		Email:         req.Email,
		Password:      req.Password,
		Role:          req.Role,
		LicenseNumber: req.LicenseNumber,
		IPAddress:     c.IP(),
		UserAgent:     c.Get(fiber.HeaderUserAgent),
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.AuthResponse]{
		Success:   true,
		Data:      toAuthResponse(result),
		RequestID: requestIDFromContext(c),
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req requests.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	result, err := h.authService.Login(c.UserContext(), services.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		IPAddress: c.IP(),
		UserAgent: c.Get(fiber.HeaderUserAgent),
	})
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.AuthResponse]{
		Success:   true,
		Data:      toAuthResponse(result),
		RequestID: requestIDFromContext(c),
	})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req requests.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	result, err := h.authService.Refresh(
		c.UserContext(),
		req.RefreshToken,
		c.IP(),
		c.Get(fiber.HeaderUserAgent),
	)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.AuthResponse]{
		Success:   true,
		Data:      toAuthResponse(result),
		RequestID: requestIDFromContext(c),
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req requests.LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	userID, err := authenticatedUserID(c)
	if err != nil {
		return err
	}

	if err := h.authService.Logout(c.UserContext(), services.LogoutInput{
		RefreshToken: req.RefreshToken,
		UserID:       userID,
		IPAddress:    c.IP(),
		UserAgent:    c.Get(fiber.HeaderUserAgent),
	}); err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.MessageResponse]{
		Success: true,
		Data: responses.MessageResponse{
			Message: "logged out successfully",
		},
		RequestID: requestIDFromContext(c),
	})
}

func toAuthResponse(result *services.AuthResult) responses.AuthResponse {
	return responses.AuthResponse{
		User: responses.AuthUserResponse{
			ID:            result.User.ID.String(),
			FullName:      result.User.FullName,
			Email:         strings.ToLower(strings.TrimSpace(result.User.Email)),
			Role:          string(result.User.Role),
			LicenseNumber: result.User.LicenseNumber,
			MFAEnabled:    result.User.MFAEnabled,
			IsActive:      result.User.IsActive,
			LastLoginAt:   result.User.LastLoginAt,
		},
		Tokens: responses.AuthTokensResponse{
			TokenType:        "Bearer",
			AccessToken:      result.Tokens.AccessToken,
			RefreshToken:     result.Tokens.RefreshToken,
			AccessExpiresAt:  result.Tokens.AccessExpiresAt,
			RefreshExpiresAt: result.Tokens.RefreshExpiresAt,
		},
	}
}

func requestIDFromContext(c *fiber.Ctx) string {
	requestID, _ := c.Locals("request_id").(string)
	return requestID
}
