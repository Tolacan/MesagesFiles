package requests

type CreateAdminUserRequest struct {
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	Role          string `json:"role"`
	LicenseNumber string `json:"license_number,omitempty"`
}

type UpdateAdminUserRequest struct {
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	Password      string `json:"password,omitempty"`
	Role          string `json:"role"`
	LicenseNumber string `json:"license_number,omitempty"`
}
