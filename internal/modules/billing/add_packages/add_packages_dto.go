package add_packages

type AddPackagesRequest struct {
	KodeSKU        string `json:"kode_sku" validate:"required,min=1,max=50"`
	PackageName    string `json:"nama_paket" validate:"required,min=2,max=100"`
	Price          int64  `json:"harga" validate:"gte=0"`
	RemedialChance int    `json:"kesempatan_remidi" validate:"gte=0"`
	Status         int    `json:"status" validate:"oneof=0 1"`
}

type AddPackagesResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
