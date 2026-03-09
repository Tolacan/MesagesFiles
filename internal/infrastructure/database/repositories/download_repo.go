package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
)

type DownloadRepository struct {
	pool *pgxpool.Pool
}

func NewDownloadRepository(pool *pgxpool.Pool) *DownloadRepository {
	return &DownloadRepository{pool: pool}
}

func (r *DownloadRepository) Create(ctx context.Context, download *entities.ResultDownload) error {
	query := `
		INSERT INTO result_downloads (
			id, result_id, client_id, download_token, verification_code_hash,
			code_expires_at, attempts, max_attempts, expires_at, downloaded_at,
			ip_address, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		download.ID,
		download.ResultID,
		download.ClientID,
		download.DownloadToken,
		nullIfEmpty(download.VerificationCodeHash),
		download.CodeExpiresAt,
		download.Attempts,
		download.MaxAttempts,
		download.ExpiresAt,
		download.DownloadedAt,
		nullIfEmpty(download.IPAddress),
		download.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create download: %w", err)
	}

	return nil
}

func (r *DownloadRepository) GetByToken(ctx context.Context, token uuid.UUID) (*entities.ResultDownload, error) {
	query := `
		SELECT id, result_id, client_id, download_token, verification_code_hash,
		       code_expires_at, attempts, max_attempts, expires_at, downloaded_at,
		       ip_address::text, created_at
		FROM result_downloads
		WHERE download_token = $1
	`

	download, err := scanDownload(r.pool.QueryRow(ctx, query, token))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrDownloadNotFound
		}
		return nil, fmt.Errorf("get download by token: %w", err)
	}

	return download, nil
}

func (r *DownloadRepository) GetByResultID(ctx context.Context, resultID uuid.UUID) (*entities.ResultDownload, error) {
	query := `
		SELECT id, result_id, client_id, download_token, verification_code_hash,
		       code_expires_at, attempts, max_attempts, expires_at, downloaded_at,
		       ip_address::text, created_at
		FROM result_downloads
		WHERE result_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	download, err := scanDownload(r.pool.QueryRow(ctx, query, resultID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrDownloadNotFound
		}
		return nil, fmt.Errorf("get download by result id: %w", err)
	}

	return download, nil
}

func (r *DownloadRepository) Update(ctx context.Context, download *entities.ResultDownload) error {
	query := `
		UPDATE result_downloads
		SET result_id = $2,
		    client_id = $3,
		    download_token = $4,
		    verification_code_hash = $5,
		    code_expires_at = $6,
		    attempts = $7,
		    max_attempts = $8,
		    expires_at = $9,
		    downloaded_at = $10,
		    ip_address = $11,
		    created_at = $12
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		download.ID,
		download.ResultID,
		download.ClientID,
		download.DownloadToken,
		nullIfEmpty(download.VerificationCodeHash),
		download.CodeExpiresAt,
		download.Attempts,
		download.MaxAttempts,
		download.ExpiresAt,
		download.DownloadedAt,
		nullIfEmpty(download.IPAddress),
		download.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("update download: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrDownloadNotFound
	}

	return nil
}

type downloadScanner interface {
	Scan(dest ...any) error
}

func scanDownload(scanner downloadScanner) (*entities.ResultDownload, error) {
	var download entities.ResultDownload
	var verificationCodeHash *string
	var ipAddress *string

	err := scanner.Scan(
		&download.ID,
		&download.ResultID,
		&download.ClientID,
		&download.DownloadToken,
		&verificationCodeHash,
		&download.CodeExpiresAt,
		&download.Attempts,
		&download.MaxAttempts,
		&download.ExpiresAt,
		&download.DownloadedAt,
		&ipAddress,
		&download.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if verificationCodeHash != nil {
		download.VerificationCodeHash = *verificationCodeHash
	}
	if ipAddress != nil {
		download.IPAddress = *ipAddress
	}

	return &download, nil
}
