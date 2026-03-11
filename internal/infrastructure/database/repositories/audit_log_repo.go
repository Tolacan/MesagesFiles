package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type AuditLogRepository struct {
	pool *pgxpool.Pool
}

func NewAuditLogRepository(pool *pgxpool.Pool) *AuditLogRepository {
	return &AuditLogRepository{pool: pool}
}

func (r *AuditLogRepository) Create(ctx context.Context, logEntry *entities.AuditLog) error {
	var details any
	if len(logEntry.Details) > 0 {
		payload, err := json.Marshal(logEntry.Details)
		if err != nil {
			return fmt.Errorf("marshal audit log details: %w", err)
		}
		details = payload
	}

	query := `
		INSERT INTO audit_log (
			id, user_id, user_type, action, entity_type, entity_id,
			ip_address, user_agent, details, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			NULLIF($7, '')::inet, NULLIF($8, ''), $9, $10
		)
	`

	if _, err := r.pool.Exec(
		ctx,
		query,
		logEntry.ID,
		logEntry.UserID,
		strings.TrimSpace(logEntry.UserType),
		strings.TrimSpace(logEntry.Action),
		strings.TrimSpace(logEntry.EntityType),
		logEntry.EntityID,
		strings.TrimSpace(logEntry.IPAddress),
		strings.TrimSpace(logEntry.UserAgent),
		details,
		logEntry.CreatedAt,
	); err != nil {
		return fmt.Errorf("create audit log: %w", err)
	}

	return nil
}

func (r *AuditLogRepository) List(ctx context.Context, filter ports.AuditLogFilter, page ports.Pagination) ([]*entities.AuditLog, int64, error) {
	perPage := page.PerPage
	if perPage <= 0 {
		perPage = 20
	}

	currentPage := page.Page
	if currentPage <= 0 {
		currentPage = 1
	}

	offset := (currentPage - 1) * perPage
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 7)
	argPos := 1

	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argPos))
		args = append(args, *filter.UserID)
		argPos++
	}
	if strings.TrimSpace(filter.Action) != "" {
		conditions = append(conditions, fmt.Sprintf("action = $%d", argPos))
		args = append(args, strings.TrimSpace(filter.Action))
		argPos++
	}
	if strings.TrimSpace(filter.EntityType) != "" {
		conditions = append(conditions, fmt.Sprintf("entity_type = $%d", argPos))
		args = append(args, strings.TrimSpace(filter.EntityType))
		argPos++
	}
	if filter.From != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argPos))
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argPos))
		args = append(args, *filter.To)
		argPos++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM audit_log" + whereClause
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit logs: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT id, user_id, user_type, action, entity_type, entity_id,
		       ip_address::text, user_agent, details, created_at
		FROM audit_log
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)
	args = append(args, perPage, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	logs := make([]*entities.AuditLog, 0, perPage)
	for rows.Next() {
		entry, scanErr := scanAuditLog(rows)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("scan audit log: %w", scanErr)
		}
		logs = append(logs, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate audit logs: %w", err)
	}

	return logs, total, nil
}

type auditLogScanner interface {
	Scan(dest ...any) error
}

func scanAuditLog(scanner auditLogScanner) (*entities.AuditLog, error) {
	var entry entities.AuditLog
	var entityID *uuid.UUID
	var ipAddress *string
	var userAgent *string
	var rawDetails []byte

	if err := scanner.Scan(
		&entry.ID,
		&entry.UserID,
		&entry.UserType,
		&entry.Action,
		&entry.EntityType,
		&entityID,
		&ipAddress,
		&userAgent,
		&rawDetails,
		&entry.CreatedAt,
	); err != nil {
		return nil, err
	}

	entry.EntityID = entityID
	if ipAddress != nil {
		entry.IPAddress = strings.TrimSpace(*ipAddress)
	}
	if userAgent != nil {
		entry.UserAgent = strings.TrimSpace(*userAgent)
	}
	if len(rawDetails) > 0 {
		if err := json.Unmarshal(rawDetails, &entry.Details); err != nil {
			return nil, fmt.Errorf("unmarshal audit details: %w", err)
		}
	}
	if entry.Details == nil {
		entry.Details = map[string]interface{}{}
	}

	return &entry, nil
}
