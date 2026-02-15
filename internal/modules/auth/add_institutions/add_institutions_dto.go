package add_institutions

type CreateInstitutionRequest struct {
	Name     string `json:"name" validate:"required"`
	Category string `json:"category" validate:"required"`
	Alamat   string `json:"alamat" validate:"required"`
	NoWA     string `json:"no_wa" validate:"required"`
}

type CreateInstitutionDTO struct {
	Name     string
	Category string
	Alamat   string
	NoWA     string
}
