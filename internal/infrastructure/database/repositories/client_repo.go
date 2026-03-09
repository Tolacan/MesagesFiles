package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type ClientRepository struct {
	pool *pgxpool.Pool
}

func NewClientRepository(pool *pgxpool.Pool) *ClientRepository {
	return &ClientRepository{pool: pool}
}

func (r *ClientRepository) Create(ctx context.Context, client *entities.Client) error {
	query := `
		INSERT INTO clients (
			id, full_name, phone_number_encrypted, phone_number_hash, date_of_birth,
			government_id_encrypted, email, whatsapp_verified, whatsapp_opted_in_at,
			status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		client.ID,
		client.FullName,
		client.PhoneNumberEncrypted,
		client.PhoneNumberHash,
		client.DateOfBirth,
		nullBytes(client.GovernmentIDEncrypted),
		nullIfEmpty(client.Email),
		client.WhatsAppVerified,
		client.WhatsAppOptedInAt,
		client.Status,
		client.CreatedAt,
		client.UpdatedAt,
	)
	if err != nil {
		if isClientPhoneUniqueViolation(err) {
			return domainerrors.ErrPhoneAlreadyExists
		}

		return fmt.Errorf("create client: %w", err)
	}

	return nil
}

func (r *ClientRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Client, error) {
	query := `
		SELECT id, full_name, phone_number_encrypted, phone_number_hash, date_of_birth,
		       government_id_encrypted, email, whatsapp_verified, whatsapp_opted_in_at,
		       status, created_at, updated_at
		FROM clients
		WHERE id = $1
	`

	client, err := scanClient(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrClientNotFound
		}

		return nil, fmt.Errorf("get client by id: %w", err)
	}

	return client, nil
}

func (r *ClientRepository) GetByPhoneHash(ctx context.Context, hash string) (*entities.Client, error) {
	query := `
		SELECT id, full_name, phone_number_encrypted, phone_number_hash, date_of_birth,
		       government_id_encrypted, email, whatsapp_verified, whatsapp_opted_in_at,
		       status, created_at, updated_at
		FROM clients
		WHERE phone_number_hash = $1
	`

	client, err := scanClient(r.pool.QueryRow(ctx, query, strings.TrimSpace(hash)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrClientNotFound
		}

		return nil, fmt.Errorf("get client by phone hash: %w", err)
	}

	return client, nil
}

func (r *ClientRepository) Update(ctx context.Context, client *entities.Client) error {
	query := `
		UPDATE clients
		SET full_name = $2,
		    phone_number_encrypted = $3,
		    phone_number_hash = $4,
		    date_of_birth = $5,
		    government_id_encrypted = $6,
		    email = $7,
		    whatsapp_verified = $8,
		    whatsapp_opted_in_at = $9,
		    status = $10,
		    updated_at = $11
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		client.ID,
		client.FullName,
		client.PhoneNumberEncrypted,
		client.PhoneNumberHash,
		client.DateOfBirth,
		nullBytes(client.GovernmentIDEncrypted),
		nullIfEmpty(client.Email),
		client.WhatsAppVerified,
		client.WhatsAppOptedInAt,
		client.Status,
		client.UpdatedAt,
	)
	if err != nil {
		if isClientPhoneUniqueViolation(err) {
			return domainerrors.ErrPhoneAlreadyExists
		}

		return fmt.Errorf("update client: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrClientNotFound
	}

	return nil
}

func (r *ClientRepository) List(ctx context.Context, filter ports.ClientFilter, page ports.Pagination) ([]*entities.Client, int64, error) {
	perPage := page.PerPage
	if perPage <= 0 {
		perPage = 20
	}

	currentPage := page.Page
	if currentPage <= 0 {
		currentPage = 1
	}

	whereSQL, args := buildClientFilter(filter)

	countQuery := "SELECT COUNT(*) FROM clients"
	if whereSQL != "" {
		countQuery += " WHERE " + whereSQL
	}

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count clients: %w", err)
	}

	selectQuery := `
		SELECT id, full_name, phone_number_encrypted, phone_number_hash, date_of_birth,
		       government_id_encrypted, email, whatsapp_verified, whatsapp_opted_in_at,
		       status, created_at, updated_at
		FROM clients
	`
	if whereSQL != "" {
		selectQuery += " WHERE " + whereSQL
	}

	offset := (currentPage - 1) * perPage
	args = append(args, perPage, offset)
	selectQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list clients: %w", err)
	}
	defer rows.Close()

	clients := make([]*entities.Client, 0, perPage)
	for rows.Next() {
		client, err := scanClient(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan client: %w", err)
		}

		clients = append(clients, client)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate clients: %w", err)
	}

	return clients, total, nil
}

type clientScanner interface {
	Scan(dest ...any) error
}

func scanClient(scanner clientScanner) (*entities.Client, error) {
	var client entities.Client
	var governmentIDEncrypted []byte
	var email *string
	var whatsappOptedInAt *time.Time

	err := scanner.Scan(
		&client.ID,
		&client.FullName,
		&client.PhoneNumberEncrypted,
		&client.PhoneNumberHash,
		&client.DateOfBirth,
		&governmentIDEncrypted,
		&email,
		&client.WhatsAppVerified,
		&whatsappOptedInAt,
		&client.Status,
		&client.CreatedAt,
		&client.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	client.GovernmentIDEncrypted = governmentIDEncrypted
	client.WhatsAppOptedInAt = whatsappOptedInAt
	if email != nil {
		client.Email = *email
	}

	return &client, nil
}

func buildClientFilter(filter ports.ClientFilter) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 4)

	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}

	search := strings.TrimSpace(filter.Search)
	phoneHash := strings.TrimSpace(filter.PhoneHash)
	switch {
	case search != "" && phoneHash != "":
		args = append(args, "%"+search+"%")
		searchPlaceholder := len(args)
		args = append(args, phoneHash)
		phonePlaceholder := len(args)
		clauses = append(
			clauses,
			fmt.Sprintf("(full_name ILIKE $%d OR email ILIKE $%d OR phone_number_hash = $%d)", searchPlaceholder, searchPlaceholder, phonePlaceholder),
		)
	case search != "":
		args = append(args, "%"+search+"%")
		placeholder := len(args)
		clauses = append(clauses, fmt.Sprintf("(full_name ILIKE $%d OR email ILIKE $%d)", placeholder, placeholder))
	case phoneHash != "":
		args = append(args, phoneHash)
		clauses = append(clauses, fmt.Sprintf("phone_number_hash = $%d", len(args)))
	}

	return strings.Join(clauses, " AND "), args
}

func nullBytes(value []byte) any {
	if len(value) == 0 {
		return nil
	}

	return value
}

func isClientPhoneUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}

	return pgErr.ConstraintName == "clients_phone_number_hash_key" || strings.Contains(pgErr.Message, "phone_number_hash")
}
