package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
	hashutil "github.com/lab-api/lab-api/pkg/hash"
)

const signedDownloadURLTTL = 5 * time.Minute

type DownloadInitView struct {
	Token                uuid.UUID
	VerificationRequired bool
	ExpiresAt            time.Time
	CodeExpiresAt        *time.Time
	DebugCode            string
}

type DownloadVerifyView struct {
	DownloadURL string
	ExpiresAt   time.Time
}

type DownloadService struct {
	downloadRepo         ports.DownloadRepository
	resultRepo           ports.ResultRepository
	storage              ports.StorageProvider
	verificationCodeTTL  time.Duration
	downloadURLTTL       time.Duration
	exposeDebugCodeInAPI bool
	notifier             *NotificationService
	audit                *AuditService
}

func NewDownloadService(
	downloadRepo ports.DownloadRepository,
	resultRepo ports.ResultRepository,
	storage ports.StorageProvider,
	verificationCodeTTL time.Duration,
	downloadURLTTL time.Duration,
	exposeDebugCodeInAPI bool,
	notifier *NotificationService,
	audit *AuditService,
) *DownloadService {
	if verificationCodeTTL <= 0 {
		verificationCodeTTL = 10 * time.Minute
	}
	if downloadURLTTL <= 0 {
		downloadURLTTL = signedDownloadURLTTL
	}

	return &DownloadService{
		downloadRepo:         downloadRepo,
		resultRepo:           resultRepo,
		storage:              storage,
		verificationCodeTTL:  verificationCodeTTL,
		downloadURLTTL:       downloadURLTTL,
		exposeDebugCodeInAPI: exposeDebugCodeInAPI,
		notifier:             notifier,
		audit:                audit,
	}
}

func (s *DownloadService) Initiate(ctx context.Context, token uuid.UUID, ipAddress, userAgent string) (*DownloadInitView, error) {
	download, err := s.downloadRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if err := validateDownloadAccess(download, time.Now().UTC()); err != nil {
		return nil, err
	}

	code, err := generateVerificationCode(6)
	if err != nil {
		return nil, fmt.Errorf("generate verification code: %w", err)
	}

	now := time.Now().UTC()
	codeExpiresAt := now.Add(s.verificationCodeTTL)
	download.VerificationCodeHash = hashutil.SHA256Hex(code)
	download.CodeExpiresAt = &codeExpiresAt
	download.IPAddress = strings.TrimSpace(ipAddress)
	if err := s.downloadRepo.Update(ctx, download); err != nil {
		return nil, err
	}

	view := &DownloadInitView{
		Token:                download.DownloadToken,
		VerificationRequired: true,
		ExpiresAt:            download.ExpiresAt,
		CodeExpiresAt:        download.CodeExpiresAt,
	}
	if s.exposeDebugCodeInAPI {
		view.DebugCode = code
	}

	if s.notifier != nil {
		go func(clientID uuid.UUID, resultID uuid.UUID, verificationCode string) {
			notificationCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			if notifyErr := s.notifier.SendDownloadCode(notificationCtx, clientID, &resultID, verificationCode); notifyErr != nil {
				log.Error().
					Err(notifyErr).
					Str("client_id", clientID.String()).
					Str("result_id", resultID.String()).
					Msg("failed to send whatsapp download code")
			}
		}(download.ClientID, download.ResultID, code)
	}

	safeAuditLog(ctx, s.audit, AuditActor{
		UserID:    uuid.Nil,
		UserType:  auditUserTypeSystem,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}, "download.initiated", "result_download", &download.ID, map[string]any{
		"result_id": download.ResultID.String(),
		"token":     download.DownloadToken.String(),
	})

	return view, nil
}

func (s *DownloadService) Verify(ctx context.Context, token uuid.UUID, code, ipAddress, userAgent string) (*DownloadVerifyView, error) {
	download, err := s.downloadRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if err := validateDownloadAccess(download, now); err != nil {
		return nil, err
	}
	if download.Attempts >= download.MaxAttempts {
		return nil, domainerrors.ErrMaxAttemptsExceeded
	}

	normalizedCode := strings.TrimSpace(code)
	if len(normalizedCode) != 6 {
		download.Attempts++
		download.IPAddress = strings.TrimSpace(ipAddress)
		_ = s.downloadRepo.Update(ctx, download)
		if download.Attempts >= download.MaxAttempts {
			return nil, domainerrors.ErrMaxAttemptsExceeded
		}
		return nil, domainerrors.ErrInvalidCode
	}

	download.Attempts++
	download.IPAddress = strings.TrimSpace(ipAddress)
	if download.CodeExpiresAt == nil || now.After(*download.CodeExpiresAt) || download.VerificationCodeHash == "" {
		if err := s.downloadRepo.Update(ctx, download); err != nil {
			return nil, err
		}
		return nil, domainerrors.ErrCodeExpired
	}

	if hashutil.SHA256Hex(normalizedCode) != download.VerificationCodeHash {
		if err := s.downloadRepo.Update(ctx, download); err != nil {
			return nil, err
		}
		if download.Attempts >= download.MaxAttempts {
			return nil, domainerrors.ErrMaxAttemptsExceeded
		}
		return nil, domainerrors.ErrInvalidCode
	}

	result, err := s.resultRepo.GetByID(ctx, download.ResultID)
	if err != nil {
		return nil, err
	}
	if result.Status != entities.ResultStatusPublished && result.Status != entities.ResultStatusDelivered {
		return nil, domainerrors.ErrResultNotVerified
	}

	expiresAt := now.Add(s.downloadURLTTL)
	downloadURL, err := s.storage.GetSignedURL(ctx, result.FilePath, s.downloadURLTTL)
	if err != nil {
		return nil, err
	}

	download.DownloadedAt = &now
	download.VerificationCodeHash = ""
	download.CodeExpiresAt = nil
	if err := s.downloadRepo.Update(ctx, download); err != nil {
		return nil, err
	}

	if result.Status == entities.ResultStatusPublished {
		result.Status = entities.ResultStatusDelivered
		result.DeliveredAt = &now
		if err := s.resultRepo.Update(ctx, result); err != nil {
			log.Error().
				Err(err).
				Str("result_id", result.ID.String()).
				Str("download_id", download.ID.String()).
				Msg("failed to mark result as delivered after successful download")
		}
	}

	safeAuditLog(ctx, s.audit, AuditActor{
		UserID:    uuid.Nil,
		UserType:  auditUserTypeSystem,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}, "download.verified", "result_download", &download.ID, map[string]any{
		"result_id":    download.ResultID.String(),
		"download_url": downloadURL,
	})

	return &DownloadVerifyView{
		DownloadURL: downloadURL,
		ExpiresAt:   expiresAt,
	}, nil
}

func validateDownloadAccess(download *entities.ResultDownload, now time.Time) error {
	if now.After(download.ExpiresAt) {
		return domainerrors.ErrDownloadLinkExpired
	}
	if download.DownloadedAt != nil {
		return domainerrors.ErrDownloadAlreadyUsed
	}
	if download.Attempts >= download.MaxAttempts {
		return domainerrors.ErrMaxAttemptsExceeded
	}

	return nil
}

func generateVerificationCode(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be positive")
	}

	var builder strings.Builder
	builder.Grow(length)
	for i := 0; i < length; i++ {
		value, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		builder.WriteByte(byte('0' + value.Int64()))
	}

	return builder.String(), nil
}
