package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type UploadResultInput struct {
	OrderID      uuid.UUID
	UploadedBy   uuid.UUID
	FileBytes    []byte
	FileChecksum string
}

type ListResultsInput struct {
	Page    int
	PerPage int
}

type ResultView struct {
	ID           uuid.UUID
	OrderID      uuid.UUID
	ClientID     uuid.UUID
	UploadedBy   uuid.UUID
	FilePath     string
	FileChecksum string
	VerifiedBy   *uuid.UUID
	Status       entities.ResultStatus
	UploadedAt   time.Time
	VerifiedAt   *time.Time
	PublishedAt  *time.Time
	DeliveredAt  *time.Time
}

type ResultService struct {
	resultRepo ports.ResultRepository
	orderRepo  ports.OrderRepository
	storage    ports.StorageProvider
}

func NewResultService(
	resultRepo ports.ResultRepository,
	orderRepo ports.OrderRepository,
	storage ports.StorageProvider,
) *ResultService {
	return &ResultService{
		resultRepo: resultRepo,
		orderRepo:  orderRepo,
		storage:    storage,
	}
}

func (s *ResultService) Upload(ctx context.Context, input UploadResultInput) (*ResultView, error) {
	_, err := s.resultRepo.GetByChecksum(ctx, input.FileChecksum)
	if err == nil {
		return nil, domainerrors.ErrDuplicateChecksum
	}
	if !errors.Is(err, domainerrors.ErrResultNotFound) {
		return nil, err
	}

	order, err := s.orderRepo.GetByID(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	result := &entities.Result{
		ID:           uuid.New(),
		OrderID:      order.ID,
		ClientID:     order.ClientID,
		UploadedBy:   input.UploadedBy,
		FilePath:     buildResultFilePath(order.OrderNumber),
		FileChecksum: input.FileChecksum,
		Status:       entities.ResultStatusDraft,
		UploadedAt:   now,
	}
	result.FilePath = strings.Replace(result.FilePath, "{result_id}", result.ID.String(), 1)

	if err := s.storage.UploadPDF(ctx, result.FilePath, bytes.NewReader(input.FileBytes), "application/pdf"); err != nil {
		return nil, err
	}

	if err := s.resultRepo.Create(ctx, result); err != nil {
		_ = s.storage.Delete(ctx, result.FilePath)
		return nil, err
	}

	return toResultView(result), nil
}

func (s *ResultService) List(ctx context.Context, input ListResultsInput) ([]*ResultView, int64, error) {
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

	results, total, err := s.resultRepo.List(ctx, pagination)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*ResultView, 0, len(results))
	for _, result := range results {
		items = append(items, toResultView(result))
	}

	return items, total, nil
}

func (s *ResultService) Verify(ctx context.Context, resultID, chemistID uuid.UUID) (*ResultView, error) {
	result, err := s.resultRepo.GetByID(ctx, resultID)
	if err != nil {
		return nil, err
	}

	if err := result.CanBeVerifiedBy(chemistID); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	result.Status = entities.ResultStatusVerified
	result.VerifiedBy = &chemistID
	result.VerifiedAt = &now

	if err := s.resultRepo.Update(ctx, result); err != nil {
		return nil, err
	}

	return toResultView(result), nil
}

func (s *ResultService) Publish(ctx context.Context, resultID uuid.UUID) (*ResultView, error) {
	result, err := s.resultRepo.GetByID(ctx, resultID)
	if err != nil {
		return nil, err
	}

	if result.Status != entities.ResultStatusVerified {
		return nil, domainerrors.ErrResultNotVerified
	}

	now := time.Now().UTC()
	result.Status = entities.ResultStatusPublished
	result.PublishedAt = &now

	if err := s.resultRepo.Update(ctx, result); err != nil {
		return nil, err
	}

	return toResultView(result), nil
}

func buildResultFilePath(orderNumber string) string {
	normalizedOrderNumber := strings.TrimSpace(orderNumber)
	if normalizedOrderNumber == "" {
		normalizedOrderNumber = "unknown-order"
	}

	return fmt.Sprintf("results/%s/{result_id}.pdf", normalizedOrderNumber)
}

func toResultView(result *entities.Result) *ResultView {
	return &ResultView{
		ID:           result.ID,
		OrderID:      result.OrderID,
		ClientID:     result.ClientID,
		UploadedBy:   result.UploadedBy,
		FilePath:     result.FilePath,
		FileChecksum: result.FileChecksum,
		VerifiedBy:   result.VerifiedBy,
		Status:       result.Status,
		UploadedAt:   result.UploadedAt,
		VerifiedAt:   result.VerifiedAt,
		PublishedAt:  result.PublishedAt,
		DeliveredAt:  result.DeliveredAt,
	}
}
