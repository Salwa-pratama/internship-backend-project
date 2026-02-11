package edit_packages

// UpdatePackageRequest represents the request body for updating a package
// Sesuai dokumen:
// - kode_sku diambil dari path, bukan dari body
// - semua field wajib
// - status menggunakan integer (0 / 1)
type UpdatePackageRequest struct {
	NamaPaket        string `json:"nama_paket" validate:"required"`
	Harga            int    `json:"harga" validate:"required,gte=0"`
	KesempatanRemidi int    `json:"kesempatan_remidi" validate:"required,gte=0"`
	Status           int    `json:"status" validate:"required,oneof=0 1"`
}

// PackageResponse represents the response for package operations
type UpdatePackageResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
