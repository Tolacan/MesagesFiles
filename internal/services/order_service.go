package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type CreateOrderInput struct {
	ClientID       uuid.UUID
	CreatedBy      uuid.UUID
	Notes          string
	ItemServiceIDs []uuid.UUID
	Actor          AuditActor
}

type UpdateOrderStatusInput struct {
	Status string
	Actor  AuditActor
}

type ListOrdersInput struct {
	Page    int
	PerPage int
}

type OrderItemView struct {
	ID        uuid.UUID
	ServiceID uuid.UUID
	Status    string
	CreatedAt time.Time
}

type OrderView struct {
	ID          uuid.UUID
	ClientID    uuid.UUID
	OrderNumber string
	CreatedBy   uuid.UUID
	Status      entities.OrderStatus
	Notes       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Items       []OrderItemView
}

type OrderService struct {
	orderRepo   ports.OrderRepository
	clientRepo  ports.ClientRepository
	catalogRepo ports.CatalogRepository
	audit       *AuditService
}

func NewOrderService(
	orderRepo ports.OrderRepository,
	clientRepo ports.ClientRepository,
	catalogRepo ports.CatalogRepository,
	audit *AuditService,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		clientRepo:  clientRepo,
		catalogRepo: catalogRepo,
		audit:       audit,
	}
}

func (s *OrderService) Create(ctx context.Context, input CreateOrderInput) (*OrderView, error) {
	if _, err := s.clientRepo.GetByID(ctx, input.ClientID); err != nil {
		return nil, err
	}

	items, err := s.buildOrderItems(ctx, input.ItemServiceIDs)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	order := &entities.Order{
		ID:        uuid.New(),
		ClientID:  input.ClientID,
		CreatedBy: input.CreatedBy,
		Status:    entities.OrderStatusPending,
		Notes:     normalizeOptionalNotes(input.Notes),
		CreatedAt: now,
		UpdatedAt: now,
		Items:     items,
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.audit, input.Actor, "order.created", "order", &order.ID, map[string]any{
		"order_number": order.OrderNumber,
		"status":       order.Status,
	})

	return toOrderView(order), nil
}

func (s *OrderService) GetByID(ctx context.Context, id uuid.UUID) (*OrderView, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toOrderView(order), nil
}

func (s *OrderService) List(ctx context.Context, input ListOrdersInput) ([]*OrderView, int64, error) {
	pagination := ports.Pagination{
		Page:    input.Page,
		PerPage: input.PerPage,
	}
	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.PerPage <= 0 {
		pagination.PerPage = 20
	}
	if pagination.PerPage > 100 {
		pagination.PerPage = 100
	}

	orders, total, err := s.orderRepo.List(ctx, pagination)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*OrderView, 0, len(orders))
	for _, order := range orders {
		items = append(items, toOrderView(order))
	}

	return items, total, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, id uuid.UUID, input UpdateOrderStatusInput) (*OrderView, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	status, err := parseOrderStatus(input.Status)
	if err != nil {
		return nil, err
	}

	order.Status = status
	order.UpdatedAt = time.Now().UTC()
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.audit, input.Actor, "order.status_updated", "order", &order.ID, map[string]any{
		"order_number": order.OrderNumber,
		"status":       order.Status,
	})

	return toOrderView(order), nil
}

func (s *OrderService) buildOrderItems(ctx context.Context, serviceIDs []uuid.UUID) ([]entities.OrderItem, error) {
	if len(serviceIDs) == 0 {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "items must contain at least one service", 400)
	}

	items := make([]entities.OrderItem, 0, len(serviceIDs))
	for _, serviceID := range serviceIDs {
		item, err := s.catalogRepo.GetByID(ctx, serviceID)
		if err != nil {
			return nil, err
		}
		if !item.IsActive {
			return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "service catalog item is inactive", 400)
		}

		items = append(items, entities.OrderItem{
			ID:        uuid.New(),
			ServiceID: serviceID,
			Status:    string(entities.OrderStatusPending),
			CreatedAt: time.Now().UTC(),
		})
	}

	return items, nil
}

func parseOrderStatus(value string) (entities.OrderStatus, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(entities.OrderStatusPending):
		return entities.OrderStatusPending, nil
	case string(entities.OrderStatusInProgress):
		return entities.OrderStatusInProgress, nil
	case string(entities.OrderStatusCompleted):
		return entities.OrderStatusCompleted, nil
	case string(entities.OrderStatusDelivered):
		return entities.OrderStatusDelivered, nil
	default:
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "status is invalid", 400)
	}
}

func normalizeOptionalNotes(value string) string {
	return strings.TrimSpace(value)
}

func toOrderView(order *entities.Order) *OrderView {
	items := make([]OrderItemView, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, OrderItemView{
			ID:        item.ID,
			ServiceID: item.ServiceID,
			Status:    item.Status,
			CreatedAt: item.CreatedAt,
		})
	}

	return &OrderView{
		ID:          order.ID,
		ClientID:    order.ClientID,
		OrderNumber: order.OrderNumber,
		CreatedBy:   order.CreatedBy,
		Status:      order.Status,
		Notes:       order.Notes,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
		Items:       items,
	}
}
