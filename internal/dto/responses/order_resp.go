package responses

import "time"

type OrderItemResponse struct {
	ID        string    `json:"id"`
	ServiceID string    `json:"service_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderResponse struct {
	ID          string              `json:"id"`
	ClientID    string              `json:"client_id"`
	OrderNumber string              `json:"order_number"`
	CreatedBy   string              `json:"created_by"`
	Status      string              `json:"status"`
	Notes       string              `json:"notes,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
	Items       []OrderItemResponse `json:"items"`
}
