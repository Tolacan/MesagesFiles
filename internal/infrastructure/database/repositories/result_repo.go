package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type ResultRepository struct {
	pool *pgxpool.Pool
}

func NewResultRepository(pool *pgxpool.Pool) *ResultRepository {
	return &ResultRepository{pool: pool}
}

func (r *ResultRepository) Create(ctx context.Context, result *entities.Result) error {
	query := `
		INSERT INTO results (
			id, order_id, client_id, uploaded_by, file_path, file_checksum,
			verified_by, status, uploaded_at, verified_at, published_at, delivered_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		result.ID,
		result.OrderID,
		result.ClientID,
		result.UploadedBy,
		result.FilePath,
		result.FileChecksum,
		result.VerifiedBy,
		result.Status,
		result.UploadedAt,
		result.VerifiedAt,
		result.PublishedAt,
		result.DeliveredAt,
	)
	if err != nil {
		if isResultChecksumUniqueViolation(err) {
			return domainerrors.ErrDuplicateChecksum
		}
		return fmt.Errorf("create result: %w", err)
	}

	return nil
}

func (r *ResultRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Result, error) {
	query := `
		SELECT id, order_id, client_id, uploaded_by, file_path, file_checksum,
		       verified_by, status, uploaded_at, verified_at, published_at, delivered_at
		FROM results
		WHERE id = $1
	`

	result, err := scanResult(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrResultNotFound
		}
		return nil, fmt.Errorf("get result by id: %w", err)
	}

	return result, nil
}

func (r *ResultRepository) Update(ctx context.Context, result *entities.Result) error {
	query := `
		UPDATE results
		SET order_id = $2,
		    client_id = $3,
		    uploaded_by = $4,
		    file_path = $5,
		    file_checksum = $6,
		    verified_by = $7,
		    status = $8,
		    uploaded_at = $9,
		    verified_at = $10,
		    published_at = $11,
		    delivered_at = $12
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		result.ID,
		result.OrderID,
		result.ClientID,
		result.UploadedBy,
		result.FilePath,
		result.FileChecksum,
		result.VerifiedBy,
		result.Status,
		result.UploadedAt,
		result.VerifiedAt,
		result.PublishedAt,
		result.DeliveredAt,
	)
	if err != nil {
		if isResultChecksumUniqueViolation(err) {
			return domainerrors.ErrDuplicateChecksum
		}
		return fmt.Errorf("update result: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrResultNotFound
	}

	return nil
}

func (r *ResultRepository) List(ctx context.Context, page ports.Pagination) ([]*entities.Result, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM results`

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count results: %w", err)
	}

	perPage := page.PerPage
	if perPage <= 0 {
		perPage = 20
	}

	currentPage := page.Page
	if currentPage <= 0 {
		currentPage = 1
	}

	offset := (currentPage - 1) * perPage
	query := `
		SELECT id, order_id, client_id, uploaded_by, file_path, file_checksum,
		       verified_by, status, uploaded_at, verified_at, published_at, delivered_at
		FROM results
		ORDER BY uploaded_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list results: %w", err)
	}
	defer rows.Close()

	results := make([]*entities.Result, 0, perPage)
	for rows.Next() {
		result, err := scanResult(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan result: %w", err)
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate results: %w", err)
	}

	return results, total, nil
}

func (r *ResultRepository) GetByChecksum(ctx context.Context, checksum string) (*entities.Result, error) {
	query := `
		SELECT id, order_id, client_id, uploaded_by, file_path, file_checksum,
		       verified_by, status, uploaded_at, verified_at, published_at, delivered_at
		FROM results
		WHERE file_checksum = $1
	`

	result, err := scanResult(r.pool.QueryRow(ctx, query, checksum))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrResultNotFound
		}
		return nil, fmt.Errorf("get result by checksum: %w", err)
	}

	return result, nil
}

type resultScanner interface {
	Scan(dest ...any) error
}

func scanResult(scanner resultScanner) (*entities.Result, error) {
	var result entities.Result
	err := scanner.Scan(
		&result.ID,
		&result.OrderID,
		&result.ClientID,
		&result.UploadedBy,
		&result.FilePath,
		&result.FileChecksum,
		&result.VerifiedBy,
		&result.Status,
		&result.UploadedAt,
		&result.VerifiedAt,
		&result.PublishedAt,
		&result.DeliveredAt,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func isResultChecksumUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}

	return pgErr.ConstraintName == "idx_results_checksum" || pgErr.ConstraintName == "results_file_checksum_key"
}
