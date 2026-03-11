package services

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
	hashutil "github.com/lab-api/lab-api/pkg/hash"
	jwtutil "github.com/lab-api/lab-api/pkg/jwt"
)

type RegisterInput struct {
	FullName      string
	Email         string
	Password      string
	Role          string
	LicenseNumber string
	IPAddress     string
	UserAgent     string
}

type LoginInput struct {
	Email     string
	Password  string
	IPAddress string
	UserAgent string
}

type LogoutInput struct {
	RefreshToken string
	UserID       uuid.UUID
	IPAddress    string
	UserAgent    string
}

type AuthTokens struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type AuthResult struct {
	User   *entities.AdminUser
	Tokens AuthTokens
}

type AuthService struct {
	adminUsers    ports.AdminUserRepository
	refreshTokens ports.RefreshTokenRepository
	jwtManager    *jwtutil.Manager
	auditService  *AuditService
}

func NewAuthService(
	adminUsers ports.AdminUserRepository,
	refreshTokens ports.RefreshTokenRepository,
	jwtManager *jwtutil.Manager,
	auditService *AuditService,
) *AuthService {
	return &AuthService{
		adminUsers:    adminUsers,
		refreshTokens: refreshTokens,
		jwtManager:    jwtManager,
		auditService:  auditService,
	}
}

func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*AuthResult, error) {
	if err := validateRegisterInput(input); err != nil {
		return nil, err
	}

	_, total, err := s.adminUsers.List(ctx, ports.AdminUserFilter{}, ports.Pagination{Page: 1, PerPage: 1})
	if err != nil {
		return nil, err
	}

	if total > 0 {
		return nil, domainerrors.ErrRegistrationDisabled
	}

	_, err = s.adminUsers.GetByEmail(ctx, input.Email)
	if err == nil {
		return nil, domainerrors.ErrEmailAlreadyExists
	}

	if !errors.Is(err, domainerrors.ErrAdminUserNotFound) {
		return nil, err
	}

	passwordHash, err := hashutil.HashPassword(strings.TrimSpace(input.Password))
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	role := normalizeRole(input.Role, total == 0)
	user := &entities.AdminUser{
		ID:            uuid.New(),
		FullName:      strings.TrimSpace(input.FullName),
		Email:         normalizeEmail(input.Email),
		PasswordHash:  passwordHash,
		Role:          role,
		LicenseNumber: strings.TrimSpace(input.LicenseNumber),
		IsActive:      true,
		LastLoginAt:   &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.adminUsers.Create(ctx, user); err != nil {
		return nil, err
	}

	result, err := s.issueTokens(ctx, user, input.IPAddress, input.UserAgent)
	if err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.auditService, AuditActor{
		UserID:    user.ID,
		UserType:  auditUserTypeAdmin,
		IPAddress: input.IPAddress,
		UserAgent: input.UserAgent,
	}, "auth.register", "admin_user", &user.ID, map[string]any{
		"email": user.Email,
		"role":  string(user.Role),
	})

	return result, nil
}

func (s *AuthService) Login(ctx context.Context, input LoginInput) (*AuthResult, error) {
	if err := validateLoginInput(input); err != nil {
		return nil, err
	}

	user, err := s.adminUsers.GetByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, domainerrors.ErrAdminUserNotFound) {
			safeAuditLog(ctx, s.auditService, AuditActor{
				UserID:    uuid.Nil,
				UserType:  auditUserTypeSystem,
				IPAddress: input.IPAddress,
				UserAgent: input.UserAgent,
			}, "auth.login_failed", "auth", nil, map[string]any{
				"email":  normalizeEmail(input.Email),
				"reason": "user_not_found",
			})
			return nil, domainerrors.ErrInvalidCredentials
		}

		return nil, err
	}

	if err := hashutil.ComparePassword(user.PasswordHash, input.Password); err != nil {
		safeAuditLog(ctx, s.auditService, AuditActor{
			UserID:    user.ID,
			UserType:  auditUserTypeAdmin,
			IPAddress: input.IPAddress,
			UserAgent: input.UserAgent,
		}, "auth.login_failed", "admin_user", &user.ID, map[string]any{
			"email":  user.Email,
			"reason": "invalid_password",
		})
		return nil, domainerrors.ErrInvalidCredentials
	}

	if !user.IsActive {
		safeAuditLog(ctx, s.auditService, AuditActor{
			UserID:    user.ID,
			UserType:  auditUserTypeAdmin,
			IPAddress: input.IPAddress,
			UserAgent: input.UserAgent,
		}, "auth.login_failed", "admin_user", &user.ID, map[string]any{
			"email":  user.Email,
			"reason": "user_inactive",
		})
		return nil, domainerrors.ErrUserNotActive
	}

	now := time.Now().UTC()
	user.LastLoginAt = &now
	user.UpdatedAt = now
	if err := s.adminUsers.Update(ctx, user); err != nil {
		return nil, err
	}

	result, err := s.issueTokens(ctx, user, input.IPAddress, input.UserAgent)
	if err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.auditService, AuditActor{
		UserID:    user.ID,
		UserType:  auditUserTypeAdmin,
		IPAddress: input.IPAddress,
		UserAgent: input.UserAgent,
	}, "auth.login", "admin_user", &user.ID, map[string]any{
		"email": user.Email,
		"role":  string(user.Role),
	})

	return result, nil
}

func (s *AuthService) Refresh(ctx context.Context, rawToken, ipAddress, userAgent string) (*AuthResult, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "refresh_token is required", 400)
	}

	claims, err := s.jwtManager.ValidateRefreshToken(rawToken)
	if err != nil {
		return nil, mapTokenError(err)
	}

	tokenHash := hashutil.SHA256Hex(rawToken)
	storedToken, err := s.refreshTokens.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, err
	}

	if storedToken.RevokedAt != nil {
		return nil, domainerrors.ErrTokenInvalid
	}

	if time.Now().UTC().After(storedToken.ExpiresAt) {
		return nil, domainerrors.ErrTokenExpired
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, domainerrors.ErrTokenInvalid
	}

	if storedToken.UserID != userID {
		return nil, domainerrors.ErrTokenInvalid
	}

	user, err := s.adminUsers.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, domainerrors.ErrUserNotActive
	}

	if err := s.refreshTokens.RevokeByTokenHash(ctx, tokenHash); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, user, ipAddress, userAgent)
}

func (s *AuthService) Logout(ctx context.Context, input LogoutInput) error {
	rawToken := strings.TrimSpace(input.RefreshToken)
	if rawToken == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "refresh_token is required", 400)
	}

	claims, err := s.jwtManager.ValidateRefreshToken(rawToken)
	if err != nil {
		return mapTokenError(err)
	}

	tokenHash := hashutil.SHA256Hex(rawToken)
	storedToken, err := s.refreshTokens.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return err
	}

	if storedToken.RevokedAt != nil {
		return domainerrors.ErrTokenInvalid
	}
	if time.Now().UTC().After(storedToken.ExpiresAt) {
		return domainerrors.ErrTokenExpired
	}

	tokenUserID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return domainerrors.ErrTokenInvalid
	}
	if tokenUserID != input.UserID || storedToken.UserID != input.UserID {
		return domainerrors.ErrTokenInvalid
	}

	if err := s.refreshTokens.RevokeByTokenHash(ctx, tokenHash); err != nil {
		return err
	}

	safeAuditLog(ctx, s.auditService, AuditActor{
		UserID:    input.UserID,
		UserType:  auditUserTypeAdmin,
		IPAddress: input.IPAddress,
		UserAgent: input.UserAgent,
	}, "auth.logout", "refresh_token", nil, nil)

	return nil
}

func (s *AuthService) issueTokens(ctx context.Context, user *entities.AdminUser, ipAddress, userAgent string) (*AuthResult, error) {
	accessToken, accessExpiresAt, err := s.jwtManager.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, refreshExpiresAt, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	refreshTokenEntity := &entities.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: hashutil.SHA256Hex(refreshToken),
		ExpiresAt: refreshExpiresAt,
		CreatedAt: now,
		UserAgent: strings.TrimSpace(userAgent),
	}

	if ipAddress = strings.TrimSpace(ipAddress); ipAddress != "" {
		refreshTokenEntity.IPAddress = &ipAddress
	}

	if err := s.refreshTokens.Create(ctx, refreshTokenEntity); err != nil {
		return nil, err
	}

	return &AuthResult{
		User: user,
		Tokens: AuthTokens{
			AccessToken:      accessToken,
			RefreshToken:     refreshToken,
			AccessExpiresAt:  accessExpiresAt,
			RefreshExpiresAt: refreshExpiresAt,
		},
	}, nil
}

func validateRegisterInput(input RegisterInput) error {
	if strings.TrimSpace(input.FullName) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "full_name is required", 400)
	}

	if err := validateEmail(input.Email); err != nil {
		return err
	}

	if len(strings.TrimSpace(input.Password)) < 8 {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "password must be at least 8 characters", 400)
	}

	role := normalizeRole(input.Role, true)
	if role == entities.AdminRoleChemist && strings.TrimSpace(input.LicenseNumber) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "license_number is required for chemist role", 400)
	}

	if input.Role != "" && !isValidRole(input.Role) {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "role is invalid", 400)
	}

	return nil
}

func validateLoginInput(input LoginInput) error {
	if err := validateEmail(input.Email); err != nil {
		return err
	}

	if strings.TrimSpace(input.Password) == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "password is required", 400)
	}

	return nil
}

func validateEmail(email string) error {
	parsedEmail := strings.TrimSpace(strings.ToLower(email))
	if parsedEmail == "" {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "email is required", 400)
	}

	if _, err := mail.ParseAddress(parsedEmail); err != nil {
		return domainerrors.NewDomainError("VALIDATION_ERROR", "email is invalid", 400)
	}

	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeRole(role string, bootstrap bool) entities.AdminRole {
	switch strings.TrimSpace(strings.ToLower(role)) {
	case string(entities.AdminRoleSuperAdmin):
		return entities.AdminRoleSuperAdmin
	case string(entities.AdminRoleChemist):
		return entities.AdminRoleChemist
	case string(entities.AdminRoleReceptionist):
		return entities.AdminRoleReceptionist
	case "":
		if bootstrap {
			return entities.AdminRoleSuperAdmin
		}

		return entities.AdminRoleReceptionist
	default:
		return entities.AdminRoleReceptionist
	}
}

func isValidRole(role string) bool {
	switch strings.TrimSpace(strings.ToLower(role)) {
	case string(entities.AdminRoleSuperAdmin), string(entities.AdminRoleChemist), string(entities.AdminRoleReceptionist):
		return true
	default:
		return false
	}
}

func mapTokenError(err error) error {
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return domainerrors.ErrTokenExpired
	default:
		return domainerrors.ErrTokenInvalid
	}
}
