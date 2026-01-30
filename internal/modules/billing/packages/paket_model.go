package packages


type Package struct {
	KodeSKU string `gorm:"primaryKey;size:25" json:"kode_sku"`
	NamaPaket string `gorm:"size:25" json:"nama_paket"`
	Harga int `json:"harga"`
	KesempatanRemidi int `json:"kesempatan_remidi"`
	Status string `gorm:"size:25" json:"status"`
}


func (Package) TableName() string {
	return "packages"
}