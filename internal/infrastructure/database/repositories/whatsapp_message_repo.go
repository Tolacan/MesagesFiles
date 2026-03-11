package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type WhatsAppMessageRepository struct {
	pool *pgxpool.Pool
}

func NewWhatsAppMessageRepository(pool *pgxpool.Pool) *WhatsAppMessageRepository {
	return &WhatsAppMessageRepository{pool: pool}
}

func (r *WhatsAppMessageRepository) Create(ctx context.Context, msg *entities.WhatsAppMessage) error {
	query := `
		INSERT INTO whatsapp_messages (
			id, client_id, result_id, message_sid, template_type, status,
			error_code, error_message, sent_at, delivered_at, read_at, cost, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12, $13
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		msg.ID,
		msg.ClientID,
		msg.ResultID,
		nullIfEmpty(msg.MessageSID),
		msg.TemplateType,
		msg.Status,
		nullIfEmpty(msg.ErrorCode),
		nullIfEmpty(msg.ErrorMessage),
		msg.SentAt,
		msg.DeliveredAt,
		msg.ReadAt,
		nullFloat64(msg.Cost),
		msg.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create whatsapp message: %w", err)
	}

	return nil
}

func (r *WhatsAppMessageRepository) GetBySID(ctx context.Context, sid string) (*entities.WhatsAppMessage, error) {
	query := `
		SELECT id, client_id, result_id, message_sid, template_type, status,
		       error_code, error_message, sent_at, delivered_at, read_at, cost, created_at
		FROM whatsapp_messages
		WHERE message_sid = $1
	`

	msg, err := scanWhatsAppMessage(r.pool.QueryRow(ctx, query, strings.TrimSpace(sid)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrWhatsAppMessageNotFound
		}

		return nil, fmt.Errorf("get whatsapp message by sid: %w", err)
	}

	return msg, nil
}

func (r *WhatsAppMessageRepository) Update(ctx context.Context, msg *entities.WhatsAppMessage) error {
	query := `
		UPDATE whatsapp_messages
		SET client_id = $2,
		    result_id = $3,
		    message_sid = $4,
		    template_type = $5,
		    status = $6,
		    error_code = $7,
		    error_message = $8,
		    sent_at = $9,
		    delivered_at = $10,
		    read_at = $11,
		    cost = $12
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		msg.ID,
		msg.ClientID,
		msg.ResultID,
		nullIfEmpty(msg.MessageSID),
		msg.TemplateType,
		msg.Status,
		nullIfEmpty(msg.ErrorCode),
		nullIfEmpty(msg.ErrorMessage),
		msg.SentAt,
		msg.DeliveredAt,
		msg.ReadAt,
		nullFloat64(msg.Cost),
	)
	if err != nil {
		return fmt.Errorf("update whatsapp message: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrWhatsAppMessageNotFound
	}

	return nil
}

func (r *WhatsAppMessageRepository) List(ctx context.Context, page ports.Pagination) ([]*entities.WhatsAppMessage, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM whatsapp_messages`

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count whatsapp messages: %w", err)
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
		SELECT id, client_id, result_id, message_sid, template_type, status,
		       error_code, error_message, sent_at, delivered_at, read_at, cost, created_at
		FROM whatsapp_messages
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list whatsapp messages: %w", err)
	}
	defer rows.Close()

	items := make([]*entities.WhatsAppMessage, 0, perPage)
	for rows.Next() {
		msg, err := scanWhatsAppMessage(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan whatsapp message: %w", err)
		}

		items = append(items, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate whatsapp messages: %w", err)
	}

	return items, total, nil
}

type whatsappMessageScanner interface {
	Scan(dest ...any) error
}

func scanWhatsAppMessage(scanner whatsappMessageScanner) (*entities.WhatsAppMessage, error) {
	var msg entities.WhatsAppMessage
	var resultID *uuid.UUID
	var messageSID *string
	var errorCode *string
	var errorMessage *string
	var sentAt *time.Time
	var deliveredAt *time.Time
	var readAt *time.Time
	var cost *float64

	err := scanner.Scan(
		&msg.ID,
		&msg.ClientID,
		&resultID,
		&messageSID,
		&msg.TemplateType,
		&msg.Status,
		&errorCode,
		&errorMessage,
		&sentAt,
		&deliveredAt,
		&readAt,
		&cost,
		&msg.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	msg.ResultID = resultID
	msg.SentAt = sentAt
	msg.DeliveredAt = deliveredAt
	msg.ReadAt = readAt
	if messageSID != nil {
		msg.MessageSID = *messageSID
	}
	if errorCode != nil {
		msg.ErrorCode = *errorCode
	}
	if errorMessage != nil {
		msg.ErrorMessage = *errorMessage
	}
	if cost != nil {
		msg.Cost = *cost
	}

	return &msg, nil
}

func nullFloat64(value float64) any {
	if value == 0 {
		return nil
	}

	return value
}
