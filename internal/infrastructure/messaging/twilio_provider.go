package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	twilio "github.com/twilio/twilio-go"
	twilioclient "github.com/twilio/twilio-go/client"
	twilioapi "github.com/twilio/twilio-go/rest/api/v2010"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
)

type TwilioProvider struct {
	client            *twilio.RestClient
	fromNumber        string
	resultTplSID      string
	codeTplSID        string
	optInTplSID       string
	statusCallbackURL string
}

func NewTwilioProvider(
	accountSID, authToken, fromNumber, resultTplSID, codeTplSID, optInTplSID, statusCallbackURL string,
) *TwilioProvider {
	provider := &TwilioProvider{
		fromNumber:        strings.TrimSpace(fromNumber),
		resultTplSID:      strings.TrimSpace(resultTplSID),
		codeTplSID:        strings.TrimSpace(codeTplSID),
		optInTplSID:       strings.TrimSpace(optInTplSID),
		statusCallbackURL: normalizeStatusCallbackURL(statusCallbackURL),
	}

	if strings.TrimSpace(accountSID) == "" || strings.TrimSpace(authToken) == "" {
		return provider
	}

	provider.client = twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSID,
		Password: authToken,
	})

	return provider
}

func (p *TwilioProvider) SendVerificationOptIn(ctx context.Context, phoneNumber, labName string) (string, error) {
	return p.sendTemplate(ctx, phoneNumber, p.optInTplSID, map[string]string{
		"1": strings.TrimSpace(labName),
	})
}

func (p *TwilioProvider) SendResultNotification(
	ctx context.Context,
	phoneNumber,
	labName,
	orderNumber,
	downloadURL string,
) (string, error) {
	return p.sendTemplate(ctx, phoneNumber, p.resultTplSID, map[string]string{
		"1": strings.TrimSpace(labName),
		"2": strings.TrimSpace(orderNumber),
		"3": strings.TrimSpace(downloadURL),
	})
}

func (p *TwilioProvider) SendDownloadCode(ctx context.Context, phoneNumber, code string) (string, error) {
	return p.sendTemplate(ctx, phoneNumber, p.codeTplSID, map[string]string{
		"1": strings.TrimSpace(code),
	})
}

func (p *TwilioProvider) sendTemplate(
	ctx context.Context,
	phoneNumber, contentSID string,
	variables map[string]string,
) (string, error) {
	_ = ctx

	if p.client == nil {
		return "", fmt.Errorf("twilio client is not configured")
	}
	fromNumber, err := normalizeWhatsAppNumber(p.fromNumber)
	if err != nil {
		return "", fmt.Errorf("invalid Twilio from number: %w", err)
	}
	toNumber, err := normalizeWhatsAppNumber(phoneNumber)
	if err != nil {
		return "", fmt.Errorf("invalid destination number: %w", err)
	}

	contentSID = strings.TrimSpace(contentSID)
	if contentSID == "" {
		return "", fmt.Errorf("twilio content sid is required")
	}

	payload, err := json.Marshal(variables)
	if err != nil {
		return "", fmt.Errorf("marshal twilio content variables: %w", err)
	}

	params := &twilioapi.CreateMessageParams{}
	params.SetFrom(fromNumber)
	params.SetTo(toNumber)
	params.SetContentSid(contentSID)
	params.SetContentVariables(string(payload))
	if p.statusCallbackURL != "" {
		params.SetStatusCallback(p.statusCallbackURL)
	}

	resp, err := p.client.Api.CreateMessage(params)
	if err != nil {
		return "", mapTwilioSendError(err)
	}
	if resp == nil || resp.Sid == nil {
		return "", fmt.Errorf("create twilio message: empty response sid")
	}

	return *resp.Sid, nil
}

func normalizeWhatsAppNumber(phoneNumber string) (string, error) {
	normalized := strings.TrimSpace(phoneNumber)
	if strings.HasPrefix(strings.ToLower(normalized), "whatsapp:") {
		normalized = strings.TrimSpace(normalized[len("whatsapp:"):])
	}
	if normalized == "" || !strings.HasPrefix(normalized, "+") {
		return "", fmt.Errorf("phone number must use E.164 format")
	}
	for _, ch := range normalized[1:] {
		if ch < '0' || ch > '9' {
			return "", fmt.Errorf("phone number must use E.164 format")
		}
	}
	if len(normalized) < 9 || len(normalized) > 16 {
		return "", fmt.Errorf("phone number must use E.164 format")
	}

	// Twilio WhatsApp Sandbox (and some WhatsApp APIs) register Mexican numbers as +521XXXXXXXXX.
	// If we have +52 + 10 digits (no "1"), normalize to +521 + 10 digits so the sandbox accepts it.
	normalized = ensureMexicanWhatsAppFormat(normalized)

	return "whatsapp:" + normalized, nil
}

// ensureMexicanWhatsAppFormat converts +52 + 10 digits to +521 + 10 digits so it matches
// how Twilio/WhatsApp store Mexican numbers in the sandbox (e.g. +5219996090293).
func ensureMexicanWhatsAppFormat(e164 string) string {
	if len(e164) != 13 || e164[:3] != "+52" {
		return e164
	}
	// +52 + 10 digits → +521 + 10 digits
	return "+52" + "1" + e164[3:]
}

func normalizeStatusCallbackURL(raw string) string {
	normalized := strings.TrimSpace(raw)
	if normalized == "" {
		return ""
	}
	if strings.HasSuffix(normalized, "/status") {
		return normalized
	}

	return strings.TrimRight(normalized, "/") + "/status"
}

func mapTwilioSendError(err error) error {
	var restErr *twilioclient.TwilioRestError
	if errors.As(err, &restErr) {
		return mapTwilioCode(restErr.Code, err)
	}

	var restErrV1 *twilioclient.RestErrorV1
	if errors.As(err, &restErrV1) {
		return mapTwilioCode(restErrV1.Code, err)
	}

	return fmt.Errorf("create twilio message: %w", err)
}

func mapTwilioCode(code int, err error) error {
	switch code {
	case 63038:
		return domainerrors.ErrWhatsAppDailyLimitExceeded
	case 63015:
		return domainerrors.ErrWhatsAppSandboxNotJoined
	default:
		return fmt.Errorf("%w: %v", domainerrors.ErrWhatsAppProviderError, err)
	}
}
