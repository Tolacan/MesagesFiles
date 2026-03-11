package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
	hashutil "github.com/lab-api/lab-api/pkg/hash"
)

type CreateAdminUserInput struct {
	FullName      string
	Email         string
	Password      string
	Role          string
	LicenseNumber string
	Actor         AuditActor
}

type UpdateAdminUserInput struct {
	FullName      string
	Email         string
	Password      string
	Role          string
	LicenseNumber string
	Actor         AuditActor
}

type ListAdminUsersInput struct {
	Role     string
	IsActive *bool
	Page     int
	PerPage  int
}

type AdminUserView struct {
	ID            uuid.UUID
	FullName      string
	Email         string
	Role          entities.AdminRole
	LicenseNumber string
	MFAEnabled    bool
	IsActive      bool
	LastLoginAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AdminUserService struct {
	adminUserRepo ports.AdminUserRepository
	refreshTokens ports.RefreshTokenRepository
	auditService  *AuditService
}

func NewAdminUserService(
	adminUserRepo ports.AdminUserRepository,
	refreshTokens ports.RefreshTokenRepository,
	auditService *AuditService,
) *AdminUserService {
	return &AdminUserService{
		adminUserRepo: adminUserRepo,
		refreshTokens: refreshTokens,
		auditService:  auditService,
	}
}

func (s *AdminUserService) Create(ctx context.Context, input CreateAdminUserInput) (*AdminUserView, error) {
	if err := validateAdminUserUpsert(input.FullName, input.Email, input.Password, input.Role, input.LicenseNumber, true); err != nil {
		return nil, err
	}

	passwordHash, err := hashutil.HashPassword(strings.TrimSpace(input.Password))
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	user := &entities.AdminUser{
		ID:            uuid.New(),
		FullName:      strings.TrimSpace(input.FullName),
		Email:         normalizeEmail(input.Email),
		PasswordHash:  passwordHash,
		Role:          normalizeRole(input.Role, false),
		LicenseNumber: strings.TrimSpace(input.LicenseNumber),
		IsActive:      true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.adminUserRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.auditService, input.Actor, "admin_user.created", "admin_user", &user.ID, map[string]any{
		"email": user.Email,
		"role":  string(user.Role),
	})

	return toAdminUserView(user), nil
}

func (s *AdminUserService) GetByID(ctx context.Context, id uuid.UUID) (*AdminUserView, error) {
	user, err := s.adminUserRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toAdminUserView(user), nil
}

func (s *AdminUserService) List(ctx context.Context, input ListAdminUsersInput) ([]*AdminUserView, int64, error) {
	filter, pagination, err := normalizeAdminUserListInput(input)
	if err != nil {
		return nil, 0, err
	}

	users, total, err := s.adminUserRepo.List(ctx, filter, pagination)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*AdminUserView, 0, len(users))
	for _, user := range users {
		items = append(items, toAdminUserView(user))
	}

	return items, total, nil
}

func (s *AdminUserService) Update(ctx context.Context, id uuid.UUID, input UpdateAdminUserInput) (*AdminUserView, error) {
	if err := validateAdminUserUpsert(input.FullName, input.Email, input.Password, input.Role, input.LicenseNumber, false); err != nil {
		return nil, err
	}

	user, err := s.adminUserRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	newRole := normalizeRole(input.Role, false)
	if input.Actor.UserID == user.ID && newRole != user.Role {
		return nil, domainerrors.NewDomainError("FORBIDDEN", "cannot change your own role", 403)
	}

	user.FullName = strings.TrimSpace(input.FullName)
	user.Email = normalizeEmail(input.Email)
	user.Role = newRole
	user.LicenseNumber = strings.TrimSpace(input.LicenseNumber)
	user.UpdatedAt = time.Now().UTC()

	if strings.TrimSpace(input.Password) != "" {
		passwordHash, hashErr := hashutil.HashPassword(strings.TrimSpace(input.Password))
		if hashErr != nil {
			return nil, hashErr
		}
		user.PasswordHash = passwordHash
	}

	if err := s.adminUserRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.auditService, input.Actor, "admin_user.updated", "admin_user", &user.ID, map[string]any{
		"email": user.Email,
		"role":  string(user.Role),
	})

	return toAdminUserView(user), nil
}

func (s *AdminUserService) Deactivate(ctx context.Context, id uuid.UUID, actor AuditActor) (*AdminUserView, error) {
	user, err := s.adminUserRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.IsActive = false
	user.UpdatedAt = time.Now().UTC()
	if err := s.adminUserRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	if err := s.refreshTokens.RevokeAllByUserID(ctx, user.ID); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.auditService, actor, "admin_user.deactivated", "admin_user", &user.ID, map[string]any{
		"email": user.Email,
		"role":  string(user.Role),
	})

	return toAdminUserView(user), nil
}

func validateAdminUserUpsert(fullName, email, password, role, licenseNumber string, requirePassword bool) error {
	if len(strings.TrimSpace(fullName)) < 3 {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "full_name must be at least 3 characters", 400)
	}

	if err := validateEmail(email); err != nil {
		return err
	}

	if requirePassword {
		if len(strings.TrimSpace(password)) < 8 {
			return domainerrors.NewDomainError("VALIDATION_ERROR", "password must be at least 8 characters", 400)
		}
	} else if strings.TrimSpace(password) != "" && len(strings.TrimSpace(password)) < 8 {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "password must be at least 8 characters", 400)
	}

	if !isValidRole(role) {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "role is invalid", 400)
	}

	if normalizeRole(role, false) == entities.AdminRoleChemist && strings.TrimSpace(licenseNumber) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "license_number is required for chemist role", 400)
	}

	return nil
}

func normalizeAdminUserListInput(input ListAdminUsersInput) (ports.AdminUserFilter, ports.Pagination, error) {
	filter := ports.AdminUserFilter{
		IsActive: input.IsActive,
	}

	if strings.TrimSpace(input.Role) != "" {
		if !isValidRole(input.Role) {
			return ports.AdminUserFilter{}, ports.Pagination{}, domainerrors.NewDomainError("VALIDATION_ERROR", "role is invalid", 400)
		}
		role := normalizeRole(input.Role, false)
		filter.Role = &role
	}

	page := input.Page
	if page <= 0 {
		page = 1
	}

	perPage := input.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}

	return filter, ports.Pagination{Page: page, PerPage: perPage}, nil
}

func toAdminUserView(user *entities.AdminUser) *AdminUserView {
	return &AdminUserView{
		ID:            user.ID,
		FullName:      user.FullName,
		Email:         user.Email,
		Role:          user.Role,
		LicenseNumber: user.LicenseNumber,
		MFAEnabled:    user.MFAEnabled,
		IsActive:      user.IsActive,
		LastLoginAt:   user.LastLoginAt,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}
}
