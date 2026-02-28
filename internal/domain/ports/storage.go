package ports

import (
	"context"
	"io"
	"time"
)

type StorageProvider interface {
	UploadPDF(ctx context.Context, filePath string, data io.Reader, contentType string) error
	GetSignedURL(ctx context.Context, filePath string, expiresIn time.Duration) (string, error)
	Delete(ctx context.Context, filePath string) error
}
