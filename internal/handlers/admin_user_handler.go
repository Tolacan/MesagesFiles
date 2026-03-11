package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type AdminUserHandler struct {
	adminUserService *services.AdminUserService
}

func NewAdminUserHandler(adminUserService *services.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{adminUserService: adminUserService}
}

func (h *AdminUserHandler) Create(c *fiber.Ctx) error {
	var req requests.CreateAdminUserRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	user, err := h.adminUserService.Create(c.UserContext(), services.CreateAdminUserInput{
		FullName:      req.FullName,
		Email:         req.Email,
		Password:      req.Password,
		Role:          req.Role,
		LicenseNumber: req.LicenseNumber,
		Actor:         actor,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.AdminUserResponse]{
		Success:   true,
		Data:      toAdminUserResponse(user),
		RequestID: requestIDFromContext(c),
	})
}

func (h *AdminUserHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c.Params("id"), "id")
	if err != nil {
		return err
	}

	user, err := h.adminUserService.GetByID(c.UserContext(), id)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.AdminUserResponse]{
		Success:   true,
		Data:      toAdminUserResponse(user),
		RequestID: requestIDFromContext(c),
	})
}

func (h *AdminUserHandler) List(c *fiber.Ctx) error {
	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		return err
	}

	perPage, err := parsePositiveIntQuery(c, "per_page", 20)
	if err != nil {
		return err
	}

	var isActive *bool
	if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
		value, parseErr := strconv.ParseBool(raw)
		if parseErr != nil {
			return domainerrors.NewDomainError("VALIDATION_ERROR", "is_active must be a boolean", fiber.StatusBadRequest)
		}
		isActive = &value
	}

	users, total, err := h.adminUserService.List(c.UserContext(), services.ListAdminUsersInput{
		Role:     c.Query("role"),
		IsActive: isActive,
		Page:     page,
		PerPage:  perPage,
	})
	if err != nil {
		return err
	}

	data := make([]responses.AdminUserResponse, 0, len(users))
	for _, user := range users {
		data = append(data, toAdminUserResponse(user))
	}

	totalPages := 0
	if perPage > 0 && total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return c.JSON(responses.PaginatedResponse[responses.AdminUserResponse]{
		Success:    true,
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
		RequestID:  requestIDFromContext(c),
	})
}

func (h *AdminUserHandler) Update(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c.Params("id"), "id")
	if err != nil {
		return err
	}

	var req requests.UpdateAdminUserRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	user, err := h.adminUserService.Update(c.UserContext(), id, services.UpdateAdminUserInput{
		FullName:      req.FullName,
		Email:         req.Email,
		Password:      req.Password,
		Role:          req.Role,
		LicenseNumber: req.LicenseNumber,
		Actor:         actor,
	})
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.AdminUserResponse]{
		Success:   true,
		Data:      toAdminUserResponse(user),
		RequestID: requestIDFromContext(c),
	})
}

func (h *AdminUserHandler) Deactivate(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c.Params("id"), "id")
	if err != nil {
		return err
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	user, err := h.adminUserService.Deactivate(c.UserContext(), id, actor)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.AdminUserResponse]{
		Success:   true,
		Data:      toAdminUserResponse(user),
		RequestID: requestIDFromContext(c),
	})
}

func toAdminUserResponse(user *services.AdminUserView) responses.AdminUserResponse {
	return responses.AdminUserResponse{
		ID:            user.ID.String(),
		FullName:      user.FullName,
		Email:         user.Email,
		Role:          string(user.Role),
		LicenseNumber: user.LicenseNumber,
		MFAEnabled:    user.MFAEnabled,
		IsActive:      user.IsActive,
		LastLoginAt:   user.LastLoginAt,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}
}
