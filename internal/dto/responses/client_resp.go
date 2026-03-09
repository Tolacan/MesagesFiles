package responses

import "time"

type ClientResponse struct {
	ID                string     `json:"id"`
	FullName          string     `json:"full_name"`
	PhoneNumber       string     `json:"phone_number"`
	DateOfBirth       string     `json:"date_of_birth"`
	GovernmentID      string     `json:"government_id,omitempty"`
	Email             string     `json:"email,omitempty"`
	WhatsAppVerified  bool       `json:"whatsapp_verified"`
	WhatsAppOptedInAt *time.Time `json:"whatsapp_opted_in_at,omitempty"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
