package repositories

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) Create(ctx context.Context, order *entities.Order) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	orderNumber, err := nextOrderNumber(ctx, tx, order.CreatedAt.UTC().Year())
	if err != nil {
		return err
	}
	order.OrderNumber = orderNumber

	orderQuery := `
		INSERT INTO orders (
			id, client_id, order_number, created_by, status, notes, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err = tx.Exec(
		ctx,
		orderQuery,
		order.ID,
		order.ClientID,
		order.OrderNumber,
		order.CreatedBy,
		order.Status,
		nullIfEmpty(order.Notes),
		order.CreatedAt,
		order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}

	itemQuery := `
		INSERT INTO order_items (id, order_id, service_id, status, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	for idx := range order.Items {
		order.Items[idx].OrderID = order.ID

		_, err = tx.Exec(
			ctx,
			itemQuery,
			order.Items[idx].ID,
			order.Items[idx].OrderID,
			order.Items[idx].ServiceID,
			order.Items[idx].Status,
			order.Items[idx].CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("create order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit order transaction: %w", err)
	}

	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Order, error) {
	query := `
		SELECT id, client_id, order_number, created_by, status, notes, created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	order, err := scanOrder(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.ErrOrderNotFound
		}

		return nil, fmt.Errorf("get order by id: %w", err)
	}

	items, err := r.listItemsByOrderIDs(ctx, []uuid.UUID{order.ID})
	if err != nil {
		return nil, err
	}
	order.Items = items[order.ID]

	return order, nil
}

func (r *OrderRepository) Update(ctx context.Context, order *entities.Order) error {
	query := `
		UPDATE orders
		SET status = $2,
		    notes = $3,
		    updated_at = $4
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		order.ID,
		order.Status,
		nullIfEmpty(order.Notes),
		order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domainerrors.ErrOrderNotFound
	}

	return nil
}

func (r *OrderRepository) List(ctx context.Context, page ports.Pagination) ([]*entities.Order, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM orders`

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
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
		SELECT id, client_id, order_number, created_by, status, notes, created_at, updated_at
		FROM orders
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]*entities.Order, 0, perPage)
	orderIDs := make([]uuid.UUID, 0, perPage)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan order: %w", err)
		}

		orders = append(orders, order)
		orderIDs = append(orderIDs, order.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate orders: %w", err)
	}

	if len(orderIDs) == 0 {
		return orders, total, nil
	}

	itemsByOrderID, err := r.listItemsByOrderIDs(ctx, orderIDs)
	if err != nil {
		return nil, 0, err
	}

	for _, order := range orders {
		order.Items = itemsByOrderID[order.ID]
	}

	return orders, total, nil
}

type orderScanner interface {
	Scan(dest ...any) error
}

func scanOrder(scanner orderScanner) (*entities.Order, error) {
	var order entities.Order
	var notes *string

	err := scanner.Scan(
		&order.ID,
		&order.ClientID,
		&order.OrderNumber,
		&order.CreatedBy,
		&order.Status,
		&notes,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if notes != nil {
		order.Notes = strings.TrimSpace(*notes)
	}

	return &order, nil
}

func (r *OrderRepository) listItemsByOrderIDs(ctx context.Context, orderIDs []uuid.UUID) (map[uuid.UUID][]entities.OrderItem, error) {
	query := `
		SELECT id, order_id, service_id, status, created_at
		FROM order_items
		WHERE order_id = ANY($1::uuid[])
		ORDER BY created_at ASC
	`

	rows, err := r.pool.Query(ctx, query, orderIDs)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()

	itemsByOrderID := make(map[uuid.UUID][]entities.OrderItem, len(orderIDs))
	for rows.Next() {
		var item entities.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ServiceID, &item.Status, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}

		itemsByOrderID[item.OrderID] = append(itemsByOrderID[item.OrderID], item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return itemsByOrderID, nil
}

func nextOrderNumber(ctx context.Context, tx pgx.Tx, year int) (string, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(year)); err != nil {
		return "", fmt.Errorf("lock order number sequence: %w", err)
	}

	prefix := fmt.Sprintf("LAB-%04d-", year)
	query := `
		SELECT order_number
		FROM orders
		WHERE order_number LIKE $1
		ORDER BY order_number DESC
		LIMIT 1
	`

	var lastNumber string
	err := tx.QueryRow(ctx, query, prefix+"%").Scan(&lastNumber)
	switch {
	case err == nil:
	case errors.Is(err, pgx.ErrNoRows):
		lastNumber = ""
	default:
		return "", fmt.Errorf("get last order number: %w", err)
	}

	nextSequence := 1
	if lastNumber != "" {
		parts := strings.Split(lastNumber, "-")
		if len(parts) != 3 {
			return "", fmt.Errorf("invalid stored order number: %s", lastNumber)
		}

		value, convErr := strconv.Atoi(parts[2])
		if convErr != nil {
			return "", fmt.Errorf("parse stored order number: %w", convErr)
		}

		nextSequence = value + 1
	}

	return fmt.Sprintf("%s%05d", prefix, nextSequence), nil
}
