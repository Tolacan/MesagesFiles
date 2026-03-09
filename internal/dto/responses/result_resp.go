package responses

import "time"

type ResultResponse struct {
	ID            string     `json:"id"`
	OrderID       string     `json:"order_id"`
	ClientID      string     `json:"client_id"`
	UploadedBy    string     `json:"uploaded_by"`
	DownloadToken *string    `json:"download_token,omitempty"`
	FilePath      string     `json:"file_path"`
	FileChecksum  string     `json:"file_checksum"`
	VerifiedBy    *string    `json:"verified_by,omitempty"`
	Status        string     `json:"status"`
	UploadedAt    time.Time  `json:"uploaded_at"`
	VerifiedAt    *time.Time `json:"verified_at,omitempty"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	DeliveredAt   *time.Time `json:"delivered_at,omitempty"`
}
