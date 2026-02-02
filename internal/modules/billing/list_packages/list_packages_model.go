package list_packages

import "gorm.io/gorm"

// model tabel database
type Package struct {
	gorm.Model
	KodeSku string `gorm:"column: kode_sku;type:varchar(25);not null"`
	NamaPaket string `gorm:"column:nama_paket;type:varchar(25);not null"`
	Harga int `gorm:"column:harga;not null"`
	KesempatanRemidi int `gorm:"column:kesempatan_remidi;not null"`
	Status string `gorm:"column:status;type:varchar(25);not null;default:aktif"`
}
func (Package) TableName() string {
	return  "packages"
}
