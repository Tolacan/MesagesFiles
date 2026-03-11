package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type UploadResultInput struct {
	OrderID      uuid.UUID
	UploadedBy   uuid.UUID
	FileBytes    []byte
	FileChecksum string
	Actor        AuditActor
}

type ListResultsInput struct {
	Page    int
	PerPage int
}

type ResultView struct {
	ID            uuid.UUID
	OrderID       uuid.UUID
	ClientID      uuid.UUID
	UploadedBy    uuid.UUID
	DownloadToken *uuid.UUID
	FilePath      string
	FileChecksum  string
	VerifiedBy    *uuid.UUID
	Status        entities.ResultStatus
	UploadedAt    time.Time
	VerifiedAt    *time.Time
	PublishedAt   *time.Time
	DeliveredAt   *time.Time
}

type ResultService struct {
	resultRepo      ports.ResultRepository
	orderRepo       ports.OrderRepository
	downloadRepo    ports.DownloadRepository
	storage         ports.StorageProvider
	downloadLinkTTL time.Duration
	notifier        *NotificationService
	audit           *AuditService
}

func NewResultService(
	resultRepo ports.ResultRepository,
	orderRepo ports.OrderRepository,
	downloadRepo ports.DownloadRepository,
	storage ports.StorageProvider,
	downloadLinkTTL time.Duration,
	notifier *NotificationService,
	audit *AuditService,
) *ResultService {
	if downloadLinkTTL <= 0 {
		downloadLinkTTL = 48 * time.Hour
	}

	return &ResultService{
		resultRepo:      resultRepo,
		orderRepo:       orderRepo,
		downloadRepo:    downloadRepo,
		storage:         storage,
		downloadLinkTTL: downloadLinkTTL,
		notifier:        notifier,
		audit:           audit,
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

	safeAuditLog(ctx, s.audit, input.Actor, "result.uploaded", "result", &result.ID, map[string]any{
		"order_id": result.OrderID.String(),
		"status":   result.Status,
	})

	return toResultView(result, nil), nil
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
		items = append(items, toResultView(result, nil))
	}

	return items, total, nil
}

func (s *ResultService) Verify(ctx context.Context, resultID uuid.UUID, actor AuditActor) (*ResultView, error) {
	result, err := s.resultRepo.GetByID(ctx, resultID)
	if err != nil {
		return nil, err
	}

	if err := result.CanBeVerifiedBy(actor.UserID); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	result.Status = entities.ResultStatusVerified
	result.VerifiedBy = &actor.UserID
	result.VerifiedAt = &now

	if err := s.resultRepo.Update(ctx, result); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.audit, actor, "result.verified", "result", &result.ID, map[string]any{
		"order_id": result.OrderID.String(),
		"status":   result.Status,
	})

	return toResultView(result, nil), nil
}

func (s *ResultService) Publish(ctx context.Context, resultID uuid.UUID, actor AuditActor) (*ResultView, error) {
	result, err := s.resultRepo.GetByID(ctx, resultID)
	if err != nil {
		return nil, err
	}

	switch result.Status {
	case entities.ResultStatusVerified:
		now := time.Now().UTC()
		result.Status = entities.ResultStatusPublished
		result.PublishedAt = &now

		if err := s.resultRepo.Update(ctx, result); err != nil {
			return nil, err
		}
	case entities.ResultStatusPublished, entities.ResultStatusDelivered:
		// Allow retries so a missing download token can be recreated safely.
	default:
		return nil, domainerrors.ErrResultNotVerified
	}

	download, err := s.ensureDownload(ctx, result)
	if err != nil {
		return nil, err
	}

	if s.notifier != nil && download != nil {
		orderNumber := result.OrderID.String()
		if order, orderErr := s.orderRepo.GetByID(ctx, result.OrderID); orderErr != nil {
			log.Error().
				Err(orderErr).
				Str("result_id", result.ID.String()).
				Str("order_id", result.OrderID.String()).
				Msg("failed to resolve order number for result ready notification")
		} else {
			orderNumber = order.OrderNumber
		}

		go func(clientID, resultID uuid.UUID, currentOrderNumber string, token uuid.UUID) {
			notificationCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			if notifyErr := s.notifier.NotifyResultReady(notificationCtx, clientID, resultID, currentOrderNumber, token); notifyErr != nil {
				log.Error().
					Err(notifyErr).
					Str("client_id", clientID.String()).
					Str("result_id", resultID.String()).
					Str("download_token", token.String()).
					Msg("failed to send result ready whatsapp notification")
			}
		}(result.ClientID, result.ID, orderNumber, download.DownloadToken)
	}

	safeAuditLog(ctx, s.audit, actor, "result.published", "result", &result.ID, map[string]any{
		"order_id":       result.OrderID.String(),
		"status":         result.Status,
		"download_token": download.DownloadToken.String(),
	})

	return toResultView(result, download), nil
}

func buildResultFilePath(orderNumber string) string {
	normalizedOrderNumber := strings.TrimSpace(orderNumber)
	if normalizedOrderNumber == "" {
		normalizedOrderNumber = "unknown-order"
	}

	return fmt.Sprintf("results/%s/{result_id}.pdf", normalizedOrderNumber)
}

func (s *ResultService) ensureDownload(ctx context.Context, result *entities.Result) (*entities.ResultDownload, error) {
	download, err := s.downloadRepo.GetByResultID(ctx, result.ID)
	if err == nil {
		return download, nil
	}
	if !errors.Is(err, domainerrors.ErrDownloadNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	download = &entities.ResultDownload{
		ID:            uuid.New(),
		ResultID:      result.ID,
		ClientID:      result.ClientID,
		DownloadToken: uuid.New(),
		MaxAttempts:   3,
		ExpiresAt:     now.Add(s.downloadLinkTTL),
		CreatedAt:     now,
	}
	if err := s.downloadRepo.Create(ctx, download); err != nil {
		return nil, err
	}

	return download, nil
}

func toResultView(result *entities.Result, download *entities.ResultDownload) *ResultView {
	var downloadToken *uuid.UUID
	if download != nil {
		downloadToken = &download.DownloadToken
	}

	return &ResultView{
		ID:            result.ID,
		OrderID:       result.OrderID,
		ClientID:      result.ClientID,
		UploadedBy:    result.UploadedBy,
		DownloadToken: downloadToken,
		FilePath:      result.FilePath,
		FileChecksum:  result.FileChecksum,
		VerifiedBy:    result.VerifiedBy,
		Status:        result.Status,
		UploadedAt:    result.UploadedAt,
		VerifiedAt:    result.VerifiedAt,
		PublishedAt:   result.PublishedAt,
		DeliveredAt:   result.DeliveredAt,
	}
}
