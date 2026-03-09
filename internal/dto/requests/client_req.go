package requests

type CreateClientRequest struct {
	FullName     string `json:"full_name"`
	PhoneNumber  string `json:"phone_number"`
	DateOfBirth  string `json:"date_of_birth"`
	GovernmentID string `json:"government_id,omitempty"`
	Email        string `json:"email,omitempty"`
}

type UpdateClientRequest struct {
	FullName     string `json:"full_name"`
	PhoneNumber  string `json:"phone_number"`
	DateOfBirth  string `json:"date_of_birth"`
	GovernmentID string `json:"government_id,omitempty"`
	Email        string `json:"email,omitempty"`
}
