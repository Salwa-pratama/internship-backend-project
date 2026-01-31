package packages


type CreatePackageRequest struct {
	KodeSKU string `json:"kode_sku" validate:"required"`
	NamaPaket string `json:"nama_paket" validate:"required"`
	Harga int `json:"harga" validate:"required"`
	KesempatanRemidi int `json:"kesempatan_remidi" validate:"required,gte=0,lte=3"`
	Status string `json:"status" validate:"required,oneof=aktif nonaktif"`
}