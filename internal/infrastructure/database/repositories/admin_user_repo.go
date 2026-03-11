package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type AdminUserRepository struct {
	pool *pgxpool.Pool
}

func NewAdminUserRepository(pool *pgxpool.Pool) *AdminUserRepository {
	return &AdminUserRepository{pool: pool}
}

func (r *AdminUserRepository) Create(ctx context.Context, user *entities.AdminUser) error {
	query := `
		INSERT INTO admin_users (
			id, full_name, email, password_hash, role, license_number,
			mfa_secret, mfa_enabled, is_active, last_login_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		user.ID,
		user.FullName,
		strings.ToLower(strings.TrimSpace(user.Email)),
		user.PasswordHash,
		user.Role,
		nullIfEmpty(user.LicenseNumber),
		nullIfEmpty(user.MFASecret),
		user.MFAEnabled,
		user.IsActive,
		user.LastLoginAt,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domainerrors.ErrEmailAlreadyExists
		}

		return fmt.Errorf("create admin user: %w", err)
	}

	return nil
}

func (r *AdminUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.AdminUser, error) {
	query := `
		SELECT id, full_name, email, password_hash, role, license_number,
		       mfa_secret, mfa_enabled, is_active, last_login_at, created_at, updated_at
		FROM admin_users
		WHERE id = $1
	`

	user, err := scanAdminUser(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrAdminUserNotFound
		}

		return nil, fmt.Errorf("get admin user by id: %w", err)
	}

	return user, nil
}

func (r *AdminUserRepository) GetByEmail(ctx context.Context, email string) (*entities.AdminUser, error) {
	query := `
		SELECT id, full_name, email, password_hash, role, license_number,
		       mfa_secret, mfa_enabled, is_active, last_login_at, created_at, updated_at
		FROM admin_users
		WHERE email = $1
	`

	user, err := scanAdminUser(r.pool.QueryRow(ctx, query, strings.ToLower(strings.TrimSpace(email))))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrAdminUserNotFound
		}

		return nil, fmt.Errorf("get admin user by email: %w", err)
	}

	return user, nil
}

func (r *AdminUserRepository) Update(ctx context.Context, user *entities.AdminUser) error {
	query := `
		UPDATE admin_users
		SET full_name = $2,
		    email = $3,
		    password_hash = $4,
		    role = $5,
		    license_number = $6,
		    mfa_secret = $7,
		    mfa_enabled = $8,
		    is_active = $9,
		    last_login_at = $10,
		    updated_at = $11
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		user.ID,
		user.FullName,
		strings.ToLower(strings.TrimSpace(user.Email)),
		user.PasswordHash,
		user.Role,
		nullIfEmpty(user.LicenseNumber),
		nullIfEmpty(user.MFASecret),
		user.MFAEnabled,
		user.IsActive,
		user.LastLoginAt,
		user.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domainerrors.ErrEmailAlreadyExists
		}

		return fmt.Errorf("update admin user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrAdminUserNotFound
	}

	return nil
}

func (r *AdminUserRepository) List(ctx context.Context, filter ports.AdminUserFilter, page ports.Pagination) ([]*entities.AdminUser, int64, error) {
	perPage := page.PerPage
	if perPage <= 0 {
		perPage = 20
	}

	currentPage := page.Page
	if currentPage <= 0 {
		currentPage = 1
	}

	offset := (currentPage - 1) * perPage
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)
	argPos := 1
	if filter.Role != nil {
		conditions = append(conditions, fmt.Sprintf("role = $%d", argPos))
		args = append(args, *filter.Role)
		argPos++
	}
	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argPos))
		args = append(args, *filter.IsActive)
		argPos++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM admin_users" + whereClause
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin users: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT id, full_name, email, password_hash, role, license_number,
		       mfa_secret, mfa_enabled, is_active, last_login_at, created_at, updated_at
		FROM admin_users
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)
	args = append(args, perPage, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin users: %w", err)
	}
	defer rows.Close()

	users := make([]*entities.AdminUser, 0, perPage)
	for rows.Next() {
		user, err := scanAdminUser(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan admin user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin users: %w", err)
	}

	return users, total, nil
}

type adminUserScanner interface {
	Scan(dest ...any) error
}

func scanAdminUser(scanner adminUserScanner) (*entities.AdminUser, error) {
	var user entities.AdminUser
	var licenseNumber *string
	var mfaSecret *string
	err := scanner.Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&licenseNumber,
		&mfaSecret,
		&user.MFAEnabled,
		&user.IsActive,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if licenseNumber != nil {
		user.LicenseNumber = *licenseNumber
	}

	if mfaSecret != nil {
		user.MFASecret = *mfaSecret
	}

	return &user, nil
}

func nullIfEmpty(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return strings.TrimSpace(value)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
