package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type CatalogHandler struct {
	catalogService *services.CatalogService
}

func NewCatalogHandler(catalogService *services.CatalogService) *CatalogHandler {
	return &CatalogHandler{catalogService: catalogService}
}

func (h *CatalogHandler) Create(c *fiber.Ctx) error {
	var req requests.CreateCatalogRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	item, err := h.catalogService.Create(c.UserContext(), services.CreateCatalogInput{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		SampleType:      req.SampleType,
		TurnaroundHours: req.TurnaroundHours,
		Price:           req.Price,
		IsActive:        req.IsActive,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.CatalogResponse]{
		Success:   true,
		Data:      toCatalogResponse(item),
		RequestID: requestIDFromContext(c),
	})
}

func (h *CatalogHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseCatalogID(c.Params("id"))
	if err != nil {
		return err
	}

	item, err := h.catalogService.GetByID(c.UserContext(), id)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.CatalogResponse]{
		Success:   true,
		Data:      toCatalogResponse(item),
		RequestID: requestIDFromContext(c),
	})
}

func (h *CatalogHandler) List(c *fiber.Ctx) error {
	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		return err
	}

	perPage, err := parsePositiveIntQuery(c, "per_page", 20)
	if err != nil {
		return err
	}

	items, total, err := h.catalogService.List(c.UserContext(), services.ListCatalogInput{
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		return err
	}

	data := make([]responses.CatalogResponse, 0, len(items))
	for _, item := range items {
		data = append(data, toCatalogResponse(item))
	}

	totalPages := 0
	if perPage > 0 && total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return c.JSON(responses.PaginatedResponse[responses.CatalogResponse]{
		Success:    true,
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
		RequestID:  requestIDFromContext(c),
	})
}

func (h *CatalogHandler) Update(c *fiber.Ctx) error {
	id, err := parseCatalogID(c.Params("id"))
	if err != nil {
		return err
	}

	var req requests.UpdateCatalogRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	item, err := h.catalogService.Update(c.UserContext(), id, services.UpdateCatalogInput{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		SampleType:      req.SampleType,
		TurnaroundHours: req.TurnaroundHours,
		Price:           req.Price,
		IsActive:        req.IsActive,
	})
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.CatalogResponse]{
		Success:   true,
		Data:      toCatalogResponse(item),
		RequestID: requestIDFromContext(c),
	})
}

func (h *CatalogHandler) Delete(c *fiber.Ctx) error {
	id, err := parseCatalogID(c.Params("id"))
	if err != nil {
		return err
	}

	if err := h.catalogService.Delete(c.UserContext(), id); err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[any]{
		Success:   true,
		RequestID: requestIDFromContext(c),
	})
}

func toCatalogResponse(item *services.CatalogView) responses.CatalogResponse {
	return responses.CatalogResponse{
		ID:              item.ID.String(),
		Name:            item.Name,
		Description:     item.Description,
		Category:        item.Category,
		SampleType:      item.SampleType,
		TurnaroundHours: item.TurnaroundHours,
		Price:           item.Price,
		IsActive:        item.IsActive,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
}

func parseCatalogID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domainerrors.NewDomainError("VALIDATION_ERROR", "id must be a valid UUID", fiber.StatusBadRequest)
	}

	return id, nil
}
