package list_packages

// =====================
// REQUEST (Query Params)
// =====================
// Dipakai oleh controller untuk ambil query:
// - nama_paket
// - status
// - page
// - limit
type ListPackagesRequest struct {
	NamaPaket string
	Status    string
	Page      int
	Limit     int
}

// =====================
// RESPONSE DATA ITEM
// =====================
// Ini yang ada di "data": [...]
type PackageResponse struct {
	KodeSku          string `json:"kode_sku"`
	NamaPaket        string `json:"nama_paket"`
	Harga            int    `json:"harga"`
	KesempatanRemidi int    `json:"kesempatan_remidi"`
	Status           string `json:"status"`
}

// =====================
// RESPONSE META
// =====================
// Ini yang ada di "meta": {...}
type Meta struct {
	CurrentPage int `json:"current_page"`
	TotalPages  int `json:"total_pages"`
	TotalItems  int `json:"total_items"`
	Limit       int `json:"limit"`
}

// =====================
// RESPONSE WRAPPER
// =====================
// Bentuk final sesuai docs:
// { data: [...], meta: {...}, status: "success" }
type ListPackagesResponse struct {
	Data   []PackageResponse `json:"data"`
	Meta   Meta              `json:"meta"`
	Status string            `json:"status"`
}
