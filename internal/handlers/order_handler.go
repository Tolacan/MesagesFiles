package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/dto/requests"
	"github.com/lab-api/lab-api/internal/dto/responses"
	"github.com/lab-api/lab-api/internal/services"
)

type OrderHandler struct {
	orderService *services.OrderService
}

func NewOrderHandler(orderService *services.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) Create(c *fiber.Ctx) error {
	var req requests.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	clientID, err := parseOrderScopedUUID(req.ClientID, "client_id")
	if err != nil {
		return err
	}

	serviceIDs := make([]uuid.UUID, 0, len(req.Items))
	for _, item := range req.Items {
		serviceID, err := parseOrderScopedUUID(item.ServiceID, "service_id")
		if err != nil {
			return err
		}

		serviceIDs = append(serviceIDs, serviceID)
	}

	createdBy, err := authenticatedUserID(c)
	if err != nil {
		return err
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	order, err := h.orderService.Create(c.UserContext(), services.CreateOrderInput{
		ClientID:       clientID,
		CreatedBy:      createdBy,
		Notes:          req.Notes,
		ItemServiceIDs: serviceIDs,
		Actor:          actor,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.OrderResponse]{
		Success:   true,
		Data:      toOrderResponse(order),
		RequestID: requestIDFromContext(c),
	})
}

func (h *OrderHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseOrderID(c.Params("id"))
	if err != nil {
		return err
	}

	order, err := h.orderService.GetByID(c.UserContext(), id)
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.OrderResponse]{
		Success:   true,
		Data:      toOrderResponse(order),
		RequestID: requestIDFromContext(c),
	})
}

func (h *OrderHandler) List(c *fiber.Ctx) error {
	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		return err
	}

	perPage, err := parsePositiveIntQuery(c, "per_page", 20)
	if err != nil {
		return err
	}

	orders, total, err := h.orderService.List(c.UserContext(), services.ListOrdersInput{
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		return err
	}

	data := make([]responses.OrderResponse, 0, len(orders))
	for _, order := range orders {
		data = append(data, toOrderResponse(order))
	}

	totalPages := 0
	if perPage > 0 && total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return c.JSON(responses.PaginatedResponse[responses.OrderResponse]{
		Success:    true,
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
		RequestID:  requestIDFromContext(c),
	})
}

func (h *OrderHandler) UpdateStatus(c *fiber.Ctx) error {
	id, err := parseOrderID(c.Params("id"))
	if err != nil {
		return err
	}

	var req requests.UpdateOrderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return domainerrors.NewDomainError("INVALID_BODY", "request body is invalid", fiber.StatusBadRequest)
	}

	actor, err := authenticatedAuditActor(c)
	if err != nil {
		return err
	}

	order, err := h.orderService.UpdateStatus(c.UserContext(), id, services.UpdateOrderStatusInput{
		Status: req.Status,
		Actor:  actor,
	})
	if err != nil {
		return err
	}

	return c.JSON(responses.APIResponse[responses.OrderResponse]{
		Success:   true,
		Data:      toOrderResponse(order),
		RequestID: requestIDFromContext(c),
	})
}

func toOrderResponse(order *services.OrderView) responses.OrderResponse {
	items := make([]responses.OrderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, responses.OrderItemResponse{
			ID:        item.ID.String(),
			ServiceID: item.ServiceID.String(),
			Status:    item.Status,
			CreatedAt: item.CreatedAt,
		})
	}

	return responses.OrderResponse{
		ID:          order.ID.String(),
		ClientID:    order.ClientID.String(),
		OrderNumber: order.OrderNumber,
		CreatedBy:   order.CreatedBy.String(),
		Status:      string(order.Status),
		Notes:       order.Notes,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
		Items:       items,
	}
}

func parseOrderID(raw string) (uuid.UUID, error) {
	return parseOrderScopedUUID(raw, "id")
}

func parseOrderScopedUUID(raw, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domainerrors.NewDomainError("VALIDATION_ERROR", field+" must be a valid UUID", fiber.StatusBadRequest)
	}

	return id, nil
}

func authenticatedUserID(c *fiber.Ctx) (uuid.UUID, error) {
	rawUserID, _ := c.Locals("user_id").(string)
	userID, err := uuid.Parse(rawUserID)
	if err != nil {
		return uuid.Nil, domainerrors.ErrTokenInvalid
	}

	return userID, nil
}
