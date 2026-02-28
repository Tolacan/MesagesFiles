package ports

import "context"

type MessagingProvider interface {
	SendVerificationOptIn(ctx context.Context, phoneNumber, labName string) (messageSID string, err error)
	SendResultNotification(ctx context.Context, phoneNumber, labName, orderNumber, downloadURL string) (string, error)
	SendDownloadCode(ctx context.Context, phoneNumber, code string) (string, error)
}
