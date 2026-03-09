package requests

type CreateCatalogRequest struct {
	Name            string  `json:"name"`
	Description     string  `json:"description,omitempty"`
	Category        string  `json:"category"`
	SampleType      string  `json:"sample_type"`
	TurnaroundHours int     `json:"turnaround_hours"`
	Price           float64 `json:"price"`
	IsActive        *bool   `json:"is_active,omitempty"`
}

type UpdateCatalogRequest struct {
	Name            string  `json:"name"`
	Description     string  `json:"description,omitempty"`
	Category        string  `json:"category"`
	SampleType      string  `json:"sample_type"`
	TurnaroundHours int     `json:"turnaround_hours"`
	Price           float64 `json:"price"`
	IsActive        *bool   `json:"is_active,omitempty"`
}
