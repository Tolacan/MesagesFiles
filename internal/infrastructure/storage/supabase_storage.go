package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type SupabaseStorage struct {
	baseURL    string
	apiKey     string
	bucketName string
	httpClient *http.Client
}

func NewSupabaseStorage(baseURL, apiKey, bucketName string) *SupabaseStorage {
	return &SupabaseStorage{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     strings.TrimSpace(apiKey),
		bucketName: strings.TrimSpace(bucketName),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *SupabaseStorage) UploadPDF(ctx context.Context, filePath string, data io.Reader, contentType string) error {
	if err := s.validateConfig(); err != nil {
		return err
	}

	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, s.bucketName, sanitizeStoragePath(filePath))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, data)
	if err != nil {
		return fmt.Errorf("build storage upload request: %w", err)
	}

	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "false")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload pdf to storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("upload pdf to storage failed: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}

func (s *SupabaseStorage) GetSignedURL(ctx context.Context, filePath string, expiresIn time.Duration) (string, error) {
	if err := s.validateConfig(); err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/storage/v1/object/sign/%s/%s", s.baseURL, s.bucketName, sanitizeStoragePath(filePath))
	payload, err := json.Marshal(map[string]int64{
		"expiresIn": int64(expiresIn.Seconds()),
	})
	if err != nil {
		return "", fmt.Errorf("marshal signed url payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build signed url request: %w", err)
	}

	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("get signed url from storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("get signed url from storage failed: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var data struct {
		SignedURL string `json:"signedURL"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("decode signed url response: %w", err)
	}
	if data.SignedURL == "" {
		return "", fmt.Errorf("signed url response is empty")
	}

	if strings.HasPrefix(data.SignedURL, "http://") || strings.HasPrefix(data.SignedURL, "https://") {
		return data.SignedURL, nil
	}

	relativeURL := strings.TrimSpace(data.SignedURL)
	switch {
	case strings.HasPrefix(relativeURL, "/storage/v1/"):
		return s.baseURL + relativeURL, nil
	case strings.HasPrefix(relativeURL, "/object/"), strings.HasPrefix(relativeURL, "object/"):
		return s.baseURL + "/storage/v1/" + strings.TrimLeft(relativeURL, "/"), nil
	default:
		return s.baseURL + "/" + strings.TrimLeft(relativeURL, "/"), nil
	}
}

func (s *SupabaseStorage) Delete(ctx context.Context, filePath string) error {
	if err := s.validateConfig(); err != nil {
		return err
	}

	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, s.bucketName, sanitizeStoragePath(filePath))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("build storage delete request: %w", err)
	}

	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("delete pdf from storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("delete pdf from storage failed: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}

func (s *SupabaseStorage) validateConfig() error {
	if s.baseURL == "" || s.apiKey == "" || s.bucketName == "" {
		return fmt.Errorf("supabase storage is not configured")
	}
	return nil
}

func sanitizeStoragePath(filePath string) string {
	return strings.TrimLeft(strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/"), "/")
}
