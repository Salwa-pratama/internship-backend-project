package packages


type CreatePackageRequest struct {
	KodeSKU string `json:"kode_sku" validate:"required"`
	NamaPaket string `json:"nama_paket" validate:"required"`
	Harga int `json:"harga" validate:"required"`
	KesempatanRemidi int `json:"kesempatan_remidi" validate:"required"`
	Status string `json:"status" validate:"required"`
}