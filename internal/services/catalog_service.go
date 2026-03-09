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

type CreateCatalogInput struct {
	Name            string
	Description     string
	Category        string
	SampleType      string
	TurnaroundHours int
	Price           float64
	IsActive        *bool
}

type UpdateCatalogInput struct {
	Name            string
	Description     string
	Category        string
	SampleType      string
	TurnaroundHours int
	Price           float64
	IsActive        *bool
}

type ListCatalogInput struct {
	Page    int
	PerPage int
}

type CatalogView struct {
	ID              uuid.UUID
	Name            string
	Description     string
	Category        string
	SampleType      string
	TurnaroundHours int
	Price           float64
	IsActive        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type CatalogService struct {
	catalogRepo ports.CatalogRepository
}

func NewCatalogService(catalogRepo ports.CatalogRepository) *CatalogService {
	return &CatalogService{catalogRepo: catalogRepo}
}

func (s *CatalogService) Create(ctx context.Context, input CreateCatalogInput) (*CatalogView, error) {
	payload, err := buildCatalogPayload(
		input.Name,
		input.Description,
		input.Category,
		input.SampleType,
		input.TurnaroundHours,
		input.Price,
		input.IsActive,
	)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	item := &entities.ServiceCatalog{
		ID:              uuid.New(),
		Name:            payload.name,
		Description:     payload.description,
		Category:        payload.category,
		SampleType:      payload.sampleType,
		TurnaroundHours: payload.turnaroundHours,
		Price:           payload.price,
		IsActive:        payload.isActive,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.catalogRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	return toCatalogView(item), nil
}

func (s *CatalogService) GetByID(ctx context.Context, id uuid.UUID) (*CatalogView, error) {
	item, err := s.catalogRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toCatalogView(item), nil
}

func (s *CatalogService) List(ctx context.Context, input ListCatalogInput) ([]*CatalogView, int64, error) {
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

	items, total, err := s.catalogRepo.List(ctx, pagination)
	if err != nil {
		return nil, 0, err
	}

	views := make([]*CatalogView, 0, len(items))
	for _, item := range items {
		views = append(views, toCatalogView(item))
	}

	return views, total, nil
}

func (s *CatalogService) Update(ctx context.Context, id uuid.UUID, input UpdateCatalogInput) (*CatalogView, error) {
	item, err := s.catalogRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	payload, err := buildCatalogPayload(
		input.Name,
		input.Description,
		input.Category,
		input.SampleType,
		input.TurnaroundHours,
		input.Price,
		input.IsActive,
	)
	if err != nil {
		return nil, err
	}

	item.Name = payload.name
	item.Description = payload.description
	item.Category = payload.category
	item.SampleType = payload.sampleType
	item.TurnaroundHours = payload.turnaroundHours
	item.Price = payload.price
	item.IsActive = payload.isActive
	item.UpdatedAt = time.Now().UTC()

	if err := s.catalogRepo.Update(ctx, item); err != nil {
		return nil, err
	}

	return toCatalogView(item), nil
}

func (s *CatalogService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.catalogRepo.Delete(ctx, id)
}

type catalogPayload struct {
	name            string
	description     string
	category        string
	sampleType      string
	turnaroundHours int
	price           float64
	isActive        bool
}

func buildCatalogPayload(
	name string,
	description string,
	category string,
	sampleType string,
	turnaroundHours int,
	price float64,
	isActive *bool,
) (*catalogPayload, error) {
	normalizedName := strings.TrimSpace(name)
	if len(normalizedName) < 3 {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "name must be at least 3 characters", 400)
	}

	normalizedCategory := strings.TrimSpace(category)
	if normalizedCategory == "" {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "category is required", 400)
	}

	normalizedSampleType := strings.TrimSpace(sampleType)
	if normalizedSampleType == "" {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "sample_type is required", 400)
	}

	if turnaroundHours <= 0 {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "turnaround_hours must be greater than 0", 400)
	}

	if price <= 0 {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "price must be greater than 0", 400)
	}

	active := true
	if isActive != nil {
		active = *isActive
	}

	return &catalogPayload{
		name:            normalizedName,
		description:     strings.TrimSpace(description),
		category:        normalizedCategory,
		sampleType:      normalizedSampleType,
		turnaroundHours: turnaroundHours,
		price:           price,
		isActive:        active,
	}, nil
}

func toCatalogView(item *entities.ServiceCatalog) *CatalogView {
	return &CatalogView{
		ID:              item.ID,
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
