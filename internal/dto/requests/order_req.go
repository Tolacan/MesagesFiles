package requests

type CreateOrderRequest struct {
	ClientID string                   `json:"client_id"`
	Notes    string                   `json:"notes,omitempty"`
	Items    []CreateOrderItemRequest `json:"items"`
}

type CreateOrderItemRequest struct {
	ServiceID string `json:"service_id"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}
