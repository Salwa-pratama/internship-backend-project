package packages


// untuk respon dto (data transfer object)
type PackageResponse struct {
	KodeSku string `json:"kode_sku"`
	NamaPaket string `json:"nama_paket"`
	Harga int `json:"harga"`
	KesempatanRemidi int `josn:"kesempataan_remidi"`
	Status string `json:"status"`
}
