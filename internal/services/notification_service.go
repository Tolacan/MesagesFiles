package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/lab-api/lab-api/internal/domain/entities"
	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
	"github.com/lab-api/lab-api/internal/domain/ports"
	hashutil "github.com/lab-api/lab-api/pkg/hash"
)

type IncomingOptInResult struct {
	Message string
}

type NotificationService struct {
	messaging   ports.MessagingProvider
	messageRepo ports.WhatsAppMessageRepository
	clientRepo  ports.ClientRepository
	crypto      ports.CryptoProvider
	labName     string
	downloadURL string
	enabled     bool
}

func NewNotificationService(
	messaging ports.MessagingProvider,
	messageRepo ports.WhatsAppMessageRepository,
	clientRepo ports.ClientRepository,
	crypto ports.CryptoProvider,
	labName, downloadURL string,
	enabled bool,
) *NotificationService {
	return &NotificationService{
		messaging:   messaging,
		messageRepo: messageRepo,
		clientRepo:  clientRepo,
		crypto:      crypto,
		labName:     strings.TrimSpace(labName),
		downloadURL: strings.TrimSpace(downloadURL),
		enabled:     enabled && messaging != nil,
	}
}

func (s *NotificationService) NotifyResultReady(
	ctx context.Context,
	clientID, resultID uuid.UUID,
	orderNumber string,
	downloadToken uuid.UUID,
) error {
	if !s.enabled {
		log.Warn().
			Str("client_id", clientID.String()).
			Str("result_id", resultID.String()).
			Str("order_number", strings.TrimSpace(orderNumber)).
			Str("download_token", downloadToken.String()).
			Msg("twilio notifications disabled; skipping result ready whatsapp notification")
		return nil
	}

	client, phoneNumber, err := s.loadClientPhone(ctx, clientID)
	if err != nil {
		return err
	}
	if !client.WhatsAppVerified {
		return domainerrors.ErrWhatsAppNotVerified
	}

	messageSID, err := s.messaging.SendResultNotification(
		ctx,
		phoneNumber,
		s.labName,
		strings.TrimSpace(orderNumber),
		s.buildDownloadURL(downloadToken),
	)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	msg := &entities.WhatsAppMessage{
		ID:           uuid.New(),
		ClientID:     clientID,
		ResultID:     &resultID,
		MessageSID:   messageSID,
		TemplateType: entities.WATemplateResultNotification,
		Status:       entities.WAMessageStatusQueued,
		SentAt:       &now,
		CreatedAt:    now,
	}

	return s.messageRepo.Create(ctx, msg)
}

func (s *NotificationService) SendDownloadCode(
	ctx context.Context,
	clientID uuid.UUID,
	resultID *uuid.UUID,
	code string,
) error {
	if !s.enabled {
		event := log.Warn().
			Str("client_id", clientID.String()).
			Str("code", strings.TrimSpace(code))
		if resultID != nil {
			event = event.Str("result_id", resultID.String())
		}
		event.Msg("twilio notifications disabled; skipping download code whatsapp notification")
		return nil
	}

	client, phoneNumber, err := s.loadClientPhone(ctx, clientID)
	if err != nil {
		return err
	}
	if !client.WhatsAppVerified {
		return domainerrors.ErrWhatsAppNotVerified
	}

	messageSID, err := s.messaging.SendDownloadCode(ctx, phoneNumber, strings.TrimSpace(code))
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	msg := &entities.WhatsAppMessage{
		ID:           uuid.New(),
		ClientID:     clientID,
		ResultID:     resultID,
		MessageSID:   messageSID,
		TemplateType: entities.WATemplateDownloadCode,
		Status:       entities.WAMessageStatusQueued,
		SentAt:       &now,
		CreatedAt:    now,
	}

	return s.messageRepo.Create(ctx, msg)
}

func (s *NotificationService) SendOptInRequest(ctx context.Context, clientID uuid.UUID) error {
	_, phoneNumber, err := s.loadClientPhone(ctx, clientID)
	if err != nil {
		return err
	}
	if !s.enabled {
		log.Warn().
			Str("client_id", clientID.String()).
			Msg("twilio notifications disabled; skipping opt-in whatsapp notification")
		return nil
	}

	messageSID, err := s.messaging.SendVerificationOptIn(ctx, phoneNumber, s.labName)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	msg := &entities.WhatsAppMessage{
		ID:           uuid.New(),
		ClientID:     clientID,
		MessageSID:   messageSID,
		TemplateType: entities.WATemplateVerificationOptIn,
		Status:       entities.WAMessageStatusQueued,
		SentAt:       &now,
		CreatedAt:    now,
	}

	return s.messageRepo.Create(ctx, msg)
}

func (s *NotificationService) HandleStatusUpdate(
	ctx context.Context,
	messageSID, status, errorCode, errorMessage string,
) error {
	msg, err := s.messageRepo.GetBySID(ctx, strings.TrimSpace(messageSID))
	if err != nil {
		if errors.Is(err, domainerrors.ErrWhatsAppMessageNotFound) {
			log.Warn().
				Str("message_sid", strings.TrimSpace(messageSID)).
				Msg("ignoring twilio status update for unknown whatsapp message sid")
			return nil
		}
		return err
	}

	now := time.Now().UTC()
	msg.Status = normalizeMessageStatus(status)
	msg.ErrorCode = strings.TrimSpace(errorCode)
	msg.ErrorMessage = strings.TrimSpace(errorMessage)

	switch msg.Status {
	case entities.WAMessageStatusSent:
		if msg.SentAt == nil {
			msg.SentAt = &now
		}
	case entities.WAMessageStatusDelivered:
		if msg.SentAt == nil {
			msg.SentAt = &now
		}
		msg.DeliveredAt = &now
	case entities.WAMessageStatusRead:
		if msg.SentAt == nil {
			msg.SentAt = &now
		}
		if msg.DeliveredAt == nil {
			msg.DeliveredAt = &now
		}
		msg.ReadAt = &now
	case entities.WAMessageStatusFailed:
		if msg.SentAt == nil {
			msg.SentAt = &now
		}
	}

	return s.messageRepo.Update(ctx, msg)
}

func (s *NotificationService) HandleIncomingOptIn(
	ctx context.Context,
	fromPhone, body string,
) (*IncomingOptInResult, error) {
	if !isPositiveOptInReply(body) {
		return &IncomingOptInResult{
			Message: "Responde SI para confirmar tu consentimiento y recibir mensajes por WhatsApp.",
		}, nil
	}

	normalizedPhone, err := normalizeNotificationPhone(fromPhone)
	if err != nil {
		return &IncomingOptInResult{
			Message: "No pudimos identificar tu numero. Contacta al laboratorio para apoyo.",
		}, nil
	}

	client, err := s.clientRepo.GetByPhoneHash(ctx, hashutil.SHA256Hex(normalizedPhone))
	if err != nil {
		if errors.Is(err, domainerrors.ErrClientNotFound) {
			return &IncomingOptInResult{
				Message: "No encontramos tu registro. Contacta al laboratorio para apoyo.",
			}, nil
		}
		return nil, err
	}
	if client.WhatsAppVerified {
		return &IncomingOptInResult{
			Message: fmt.Sprintf("%s: tu numero ya estaba confirmado para recibir mensajes por WhatsApp.", s.labName),
		}, nil
	}

	now := time.Now().UTC()
	client.WhatsAppVerified = true
	client.WhatsAppOptedInAt = &now
	if client.Status != entities.ClientStatusSuspended {
		client.Status = entities.ClientStatusVerified
	}
	client.UpdatedAt = now

	if err := s.clientRepo.Update(ctx, client); err != nil {
		return nil, err
	}

	return &IncomingOptInResult{
		Message: fmt.Sprintf("%s: tu numero ha sido verificado correctamente para recibir mensajes por WhatsApp.", s.labName),
	}, nil
}

func (s *NotificationService) loadClientPhone(ctx context.Context, clientID uuid.UUID) (*entities.Client, string, error) {
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return nil, "", err
	}

	phoneNumber, err := s.crypto.Decrypt(client.PhoneNumberEncrypted)
	if err != nil {
		return nil, "", err
	}

	return client, strings.TrimSpace(phoneNumber), nil
}

func (s *NotificationService) buildDownloadURL(token uuid.UUID) string {
	baseURL := strings.TrimRight(s.downloadURL, "/")
	if baseURL == "" {
		return token.String()
	}

	return baseURL + "/" + token.String()
}

func normalizeMessageStatus(status string) entities.WAMessageStatus {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "sent":
		return entities.WAMessageStatusSent
	case "delivered":
		return entities.WAMessageStatusDelivered
	case "read":
		return entities.WAMessageStatusRead
	case "failed", "undelivered":
		return entities.WAMessageStatusFailed
	default:
		return entities.WAMessageStatusQueued
	}
}

func normalizeNotificationPhone(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(value), "whatsapp:") {
		value = strings.TrimSpace(value[len("whatsapp:"):])
	}
	if value == "" || !strings.HasPrefix(value, "+") {
		return "", fmt.Errorf("phone number must use E.164 format")
	}

	for _, ch := range value[1:] {
		if ch < '0' || ch > '9' {
			return "", fmt.Errorf("phone number must use E.164 format")
		}
	}

	return value, nil
}

func isPositiveOptInReply(body string) bool {
	normalized := strings.ToUpper(strings.TrimSpace(body))
	normalized = strings.NewReplacer(
		"Á", "A",
		"É", "E",
		"Í", "I",
		"Ó", "O",
		"Ú", "U",
	).Replace(normalized)

	var compact strings.Builder
	compact.Grow(len(normalized))
	for _, ch := range normalized {
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			compact.WriteRune(ch)
		}
	}

	return compact.String() == "SI"
}
