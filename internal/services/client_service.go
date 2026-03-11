package services

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
	hashutil "github.com/lab-api/lab-api/pkg/hash"
)

type CreateClientInput struct {
	FullName     string
	PhoneNumber  string
	DateOfBirth  string
	GovernmentID string
	Email        string
	Actor        AuditActor
}

type UpdateClientInput struct {
	FullName     string
	PhoneNumber  string
	DateOfBirth  string
	GovernmentID string
	Email        string
	Actor        AuditActor
}

type ListClientsInput struct {
	Status  string
	Search  string
	Page    int
	PerPage int
}

type ClientView struct {
	ID                uuid.UUID
	FullName          string
	PhoneNumber       string
	DateOfBirth       time.Time
	GovernmentID      string
	Email             string
	WhatsAppVerified  bool
	WhatsAppOptedInAt *time.Time
	Status            entities.ClientStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ClientService struct {
	clientRepo ports.ClientRepository
	crypto     ports.CryptoProvider
	audit      *AuditService
}

func NewClientService(clientRepo ports.ClientRepository, crypto ports.CryptoProvider, audit *AuditService) *ClientService {
	return &ClientService{
		clientRepo: clientRepo,
		crypto:     crypto,
		audit:      audit,
	}
}

func (s *ClientService) Create(ctx context.Context, input CreateClientInput) (*ClientView, error) {
	payload, err := s.buildClientPayload(input.FullName, input.PhoneNumber, input.DateOfBirth, input.GovernmentID, input.Email)
	if err != nil {
		return nil, err
	}

	_, err = s.clientRepo.GetByPhoneHash(ctx, payload.phoneHash)
	if err == nil {
		return nil, domainerrors.ErrPhoneAlreadyExists
	}
	if !errors.Is(err, domainerrors.ErrClientNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	client := &entities.Client{
		ID:                    uuid.New(),
		FullName:              payload.fullName,
		PhoneNumberEncrypted:  payload.phoneNumberEncrypted,
		PhoneNumberHash:       payload.phoneHash,
		DateOfBirth:           payload.dateOfBirth,
		GovernmentIDEncrypted: payload.governmentIDEncrypted,
		Email:                 payload.email,
		WhatsAppVerified:      false,
		Status:                entities.ClientStatusPending,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := s.clientRepo.Create(ctx, client); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.audit, input.Actor, "client.created", "client", &client.ID, map[string]any{
		"status": client.Status,
	})

	return s.toClientView(client)
}

func (s *ClientService) GetByID(ctx context.Context, id uuid.UUID) (*ClientView, error) {
	client, err := s.clientRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toClientView(client)
}

func (s *ClientService) List(ctx context.Context, input ListClientsInput) ([]*ClientView, int64, error) {
	filter, pagination, err := normalizeClientListInput(input)
	if err != nil {
		return nil, 0, err
	}

	clients, total, err := s.clientRepo.List(ctx, filter, pagination)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*ClientView, 0, len(clients))
	for _, client := range clients {
		item, err := s.toClientView(client)
		if err != nil {
			return nil, 0, err
		}

		items = append(items, item)
	}

	return items, total, nil
}

func (s *ClientService) Update(ctx context.Context, id uuid.UUID, input UpdateClientInput) (*ClientView, error) {
	client, err := s.clientRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	payload, err := s.buildClientPayload(input.FullName, input.PhoneNumber, input.DateOfBirth, input.GovernmentID, input.Email)
	if err != nil {
		return nil, err
	}

	existing, err := s.clientRepo.GetByPhoneHash(ctx, payload.phoneHash)
	if err == nil && existing.ID != id {
		return nil, domainerrors.ErrPhoneAlreadyExists
	}
	if err != nil && !errors.Is(err, domainerrors.ErrClientNotFound) {
		return nil, err
	}

	phoneChanged := client.PhoneNumberHash != payload.phoneHash

	client.FullName = payload.fullName
	client.PhoneNumberEncrypted = payload.phoneNumberEncrypted
	client.PhoneNumberHash = payload.phoneHash
	client.DateOfBirth = payload.dateOfBirth
	client.GovernmentIDEncrypted = payload.governmentIDEncrypted
	client.Email = payload.email
	if phoneChanged {
		client.WhatsAppVerified = false
		client.WhatsAppOptedInAt = nil
		if client.Status != entities.ClientStatusSuspended {
			client.Status = entities.ClientStatusPending
		}
	}
	client.UpdatedAt = time.Now().UTC()

	if err := s.clientRepo.Update(ctx, client); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.audit, input.Actor, "client.updated", "client", &client.ID, map[string]any{
		"status":            client.Status,
		"whatsapp_verified": client.WhatsAppVerified,
	})

	return s.toClientView(client)
}

func (s *ClientService) Suspend(ctx context.Context, id uuid.UUID, actor AuditActor) (*ClientView, error) {
	client, err := s.clientRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	client.Status = entities.ClientStatusSuspended
	client.UpdatedAt = time.Now().UTC()
	if err := s.clientRepo.Update(ctx, client); err != nil {
		return nil, err
	}

	safeAuditLog(ctx, s.audit, actor, "client.suspended", "client", &client.ID, map[string]any{
		"status": client.Status,
	})

	return s.toClientView(client)
}

type clientPayload struct {
	fullName              string
	phoneNumberEncrypted  []byte
	phoneHash             string
	dateOfBirth           time.Time
	governmentIDEncrypted []byte
	email                 string
}

func (s *ClientService) buildClientPayload(fullName, phoneNumber, dateOfBirth, governmentID, email string) (*clientPayload, error) {
	normalizedName := strings.TrimSpace(fullName)
	if len(normalizedName) < 3 {
		return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "full_name must be at least 3 characters", 400)
	}

	normalizedPhone, err := normalizePhoneNumber(phoneNumber)
	if err != nil {
		return nil, err
	}

	parsedBirthDate, err := parseBirthDate(dateOfBirth)
	if err != nil {
		return nil, err
	}

	normalizedEmail, err := normalizeOptionalClientEmail(email)
	if err != nil {
		return nil, err
	}

	phoneEncrypted, err := s.crypto.Encrypt(normalizedPhone)
	if err != nil {
		return nil, err
	}

	var governmentIDEncrypted []byte
	normalizedGovernmentID := strings.TrimSpace(governmentID)
	if normalizedGovernmentID != "" {
		if len(normalizedGovernmentID) < 6 || len(normalizedGovernmentID) > 20 {
			return nil, domainerrors.NewDomainError("VALIDATION_ERROR", "government_id must be between 6 and 20 characters", 400)
		}

		governmentIDEncrypted, err = s.crypto.Encrypt(normalizedGovernmentID)
		if err != nil {
			return nil, err
		}
	}

	return &clientPayload{
		fullName:              normalizedName,
		phoneNumberEncrypted:  phoneEncrypted,
		phoneHash:             hashutil.SHA256Hex(normalizedPhone),
		dateOfBirth:           parsedBirthDate,
		governmentIDEncrypted: governmentIDEncrypted,
		email:                 normalizedEmail,
	}, nil
}

func (s *ClientService) toClientView(client *entities.Client) (*ClientView, error) {
	phoneNumber, err := s.crypto.Decrypt(client.PhoneNumberEncrypted)
	if err != nil {
		return nil, err
	}

	var governmentID string
	if len(client.GovernmentIDEncrypted) > 0 {
		governmentID, err = s.crypto.Decrypt(client.GovernmentIDEncrypted)
		if err != nil {
			return nil, err
		}
	}

	return &ClientView{
		ID:                client.ID,
		FullName:          client.FullName,
		PhoneNumber:       phoneNumber,
		DateOfBirth:       client.DateOfBirth,
		GovernmentID:      governmentID,
		Email:             client.Email,
		WhatsAppVerified:  client.WhatsAppVerified,
		WhatsAppOptedInAt: client.WhatsAppOptedInAt,
		Status:            client.Status,
		CreatedAt:         client.CreatedAt,
		UpdatedAt:         client.UpdatedAt,
	}, nil
}

func normalizeClientListInput(input ListClientsInput) (ports.ClientFilter, ports.Pagination, error) {
	filter := ports.ClientFilter{
		Search: strings.TrimSpace(input.Search),
	}

	if strings.TrimSpace(input.Status) != "" {
		status, err := parseClientStatus(input.Status)
		if err != nil {
			return ports.ClientFilter{}, ports.Pagination{}, err
		}

		filter.Status = &status
	}

	if normalizedPhone, err := tryNormalizePhoneNumber(input.Search); err == nil {
		filter.PhoneHash = hashutil.SHA256Hex(normalizedPhone)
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

func normalizePhoneNumber(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "phone_number is required", 400)
	}

	compact := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(trimmed)
	if !strings.HasPrefix(compact, "+") {
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "phone_number must use E.164 format", 400)
	}

	digits := compact[1:]
	if len(digits) < 8 || len(digits) > 15 {
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "phone_number must use E.164 format", 400)
	}

	for _, ch := range digits {
		if ch < '0' || ch > '9' {
			return "", domainerrors.NewDomainError("VALIDATION_ERROR", "phone_number must use E.164 format", 400)
		}
	}

	return "+" + digits, nil
}

func tryNormalizePhoneNumber(input string) (string, error) {
	return normalizePhoneNumber(input)
}

func parseBirthDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, domainerrors.NewDomainError("VALIDATION_ERROR", "date_of_birth must use YYYY-MM-DD format", 400)
	}

	parsed = parsed.UTC()
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if !parsed.Before(today) {
		return time.Time{}, domainerrors.NewDomainError("VALIDATION_ERROR", "date_of_birth must be in the past", 400)
	}

	return parsed, nil
}

func normalizeOptionalClientEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" {
		return "", nil
	}

	if len(normalized) > 254 {
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "email must be at most 254 characters", 400)
	}

	if _, err := mail.ParseAddress(normalized); err != nil {
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "email is invalid", 400)
	}

	return normalized, nil
}

func parseClientStatus(value string) (entities.ClientStatus, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(entities.ClientStatusPending):
		return entities.ClientStatusPending, nil
	case string(entities.ClientStatusVerified):
		return entities.ClientStatusVerified, nil
	case string(entities.ClientStatusSuspended):
		return entities.ClientStatusSuspended, nil
	default:
		return "", domainerrors.NewDomainError("VALIDATION_ERROR", "status is invalid", 400)
	}
}
