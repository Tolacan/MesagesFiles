package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
)

type Pagination struct {
	Page    int
	PerPage int
}

type ClientFilter struct {
	Status    *entities.ClientStatus
	Search    string
	PhoneHash string
}

type AdminUserFilter struct {
	Role     *entities.AdminRole
	IsActive *bool
}

type AuditLogFilter struct {
	UserID     *uuid.UUID
	Action     string
	EntityType string
	From       *time.Time
	To         *time.Time
}

type ClientRepository interface {
	Create(ctx context.Context, client *entities.Client) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Client, error)
	GetByPhoneHash(ctx context.Context, hash string) (*entities.Client, error)
	Update(ctx context.Context, client *entities.Client) error
	List(ctx context.Context, filter ClientFilter, page Pagination) ([]*entities.Client, int64, error)
}

type AdminUserRepository interface {
	Create(ctx context.Context, user *entities.AdminUser) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.AdminUser, error)
	GetByEmail(ctx context.Context, email string) (*entities.AdminUser, error)
	Update(ctx context.Context, user *entities.AdminUser) error
	List(ctx context.Context, filter AdminUserFilter, page Pagination) ([]*entities.AdminUser, int64, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entities.RefreshToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*entities.RefreshToken, error)
	RevokeByTokenHash(ctx context.Context, tokenHash string) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID) error
}

type OrderRepository interface {
	Create(ctx context.Context, order *entities.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Order, error)
	Update(ctx context.Context, order *entities.Order) error
	List(ctx context.Context, page Pagination) ([]*entities.Order, int64, error)
}

type ResultRepository interface {
	Create(ctx context.Context, result *entities.Result) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Result, error)
	Update(ctx context.Context, result *entities.Result) error
	List(ctx context.Context, page Pagination) ([]*entities.Result, int64, error)
	GetByChecksum(ctx context.Context, checksum string) (*entities.Result, error)
}

type CatalogRepository interface {
	Create(ctx context.Context, item *entities.ServiceCatalog) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.ServiceCatalog, error)
	Update(ctx context.Context, item *entities.ServiceCatalog) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, page Pagination) ([]*entities.ServiceCatalog, int64, error)
}

type DownloadRepository interface {
	Create(ctx context.Context, download *entities.ResultDownload) error
	GetByToken(ctx context.Context, token uuid.UUID) (*entities.ResultDownload, error)
	GetByResultID(ctx context.Context, resultID uuid.UUID) (*entities.ResultDownload, error)
	Update(ctx context.Context, download *entities.ResultDownload) error
}

type AuditLogRepository interface {
	Create(ctx context.Context, log *entities.AuditLog) error
	List(ctx context.Context, filter AuditLogFilter, page Pagination) ([]*entities.AuditLog, int64, error)
}

type WhatsAppMessageRepository interface {
	Create(ctx context.Context, msg *entities.WhatsAppMessage) error
	GetBySID(ctx context.Context, sid string) (*entities.WhatsAppMessage, error)
	Update(ctx context.Context, msg *entities.WhatsAppMessage) error
	List(ctx context.Context, page Pagination) ([]*entities.WhatsAppMessage, int64, error)
}
