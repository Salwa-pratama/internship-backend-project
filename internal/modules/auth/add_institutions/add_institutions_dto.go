package add_institutions

// CreateInstitutionRequest
type CreateInstitutionRequest struct {
	Name     string `json:"name" form:"name" validate:"required,min=3,max=100"`
	Category string `json:"category" form:"category" validate:"required,max=50"`
	Alamat   string `json:"alamat" form:"alamat" validate:"required,max=255"`

	NoWA string `json:"no_wa" form:"no_wa" validate:"required,numeric,min=10,max=25"`

	Status string `json:"status" form:"status" validate:"omitempty,max=25"`
}

type CreateInstitutionDTO struct {
	Name     string
	Category string
	Alamat   string
	NoWA     string
	Status   string
	Logo     string
}

type InstitutionData struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Alamat   string `json:"alamat"`
	NoWA     string `json:"no_wa"`
	Status   string `json:"status"`
	Logo     string `json:"logo"`
}

type CreateInstitutionResponse struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    *InstitutionData `json:"data,omitempty"`
}
