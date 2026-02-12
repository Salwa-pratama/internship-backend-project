package edit_packages

// UpdatePackageRequest represents the request body for updating a package
type UpdatePackageRequest struct {
	KodeSKU          string `json:"kode_sku" validate:"required"`
	NamaPaket        string `json:"nama_paket" validate:"required"`
	Harga            *int   `json:"harga"`
	KesempatanRemidi *int   `json:"kesempatan_remidi"`
	Status           string `json:"status" validate:"required,oneof=active inactive"`
}

// PackageResponse represents the response for package operations
type PackageResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
