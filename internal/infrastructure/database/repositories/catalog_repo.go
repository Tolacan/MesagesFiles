package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type CatalogRepository struct {
	pool *pgxpool.Pool
}

func NewCatalogRepository(pool *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{pool: pool}
}

func (r *CatalogRepository) Create(ctx context.Context, item *entities.ServiceCatalog) error {
	query := `
		INSERT INTO service_catalog (
			id, name, description, category, sample_type, turnaround_hours,
			price, is_active, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		item.ID,
		item.Name,
		nullIfEmpty(item.Description),
		item.Category,
		item.SampleType,
		item.TurnaroundHours,
		item.Price,
		item.IsActive,
		item.CreatedAt,
		item.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create catalog item: %w", err)
	}

	return nil
}

func (r *CatalogRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.ServiceCatalog, error) {
	query := `
		SELECT id, name, description, category, sample_type, turnaround_hours,
		       price, is_active, created_at, updated_at
		FROM service_catalog
		WHERE id = $1
	`

	item, err := scanCatalogItem(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrCatalogNotFound
		}

		return nil, fmt.Errorf("get catalog item by id: %w", err)
	}

	return item, nil
}

func (r *CatalogRepository) Update(ctx context.Context, item *entities.ServiceCatalog) error {
	query := `
		UPDATE service_catalog
		SET name = $2,
		    description = $3,
		    category = $4,
		    sample_type = $5,
		    turnaround_hours = $6,
		    price = $7,
		    is_active = $8,
		    updated_at = $9
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		item.ID,
		item.Name,
		nullIfEmpty(item.Description),
		item.Category,
		item.SampleType,
		item.TurnaroundHours,
		item.Price,
		item.IsActive,
		item.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update catalog item: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrCatalogNotFound
	}

	return nil
}

func (r *CatalogRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM service_catalog WHERE id = $1`

	commandTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete catalog item: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrCatalogNotFound
	}

	return nil
}

func (r *CatalogRepository) List(ctx context.Context, page ports.Pagination) ([]*entities.ServiceCatalog, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM service_catalog`

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count catalog items: %w", err)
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
		SELECT id, name, description, category, sample_type, turnaround_hours,
		       price, is_active, created_at, updated_at
		FROM service_catalog
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list catalog items: %w", err)
	}
	defer rows.Close()

	items := make([]*entities.ServiceCatalog, 0, perPage)
	for rows.Next() {
		item, err := scanCatalogItem(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan catalog item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate catalog items: %w", err)
	}

	return items, total, nil
}

type catalogScanner interface {
	Scan(dest ...any) error
}

func scanCatalogItem(scanner catalogScanner) (*entities.ServiceCatalog, error) {
	var item entities.ServiceCatalog
	var description *string

	err := scanner.Scan(
		&item.ID,
		&item.Name,
		&description,
		&item.Category,
		&item.SampleType,
		&item.TurnaroundHours,
		&item.Price,
		&item.IsActive,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if description != nil {
		item.Description = strings.TrimSpace(*description)
	}

	return &item, nil
}
