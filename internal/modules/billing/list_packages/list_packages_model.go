package list_packages

import "gorm.io/gorm"

// model tabel database
type Package struct {
	gorm.Model
	// Pastikan tidak ada spasi setelah 'column:' agar GORM membacanya dengan benar
	KodeSku          string `gorm:"column:kode_sku;type:varchar(25);not null;unique"` // Tambahkan unique biar aman
	NamaPaket        string `gorm:"column:nama_paket;type:varchar(50);not null"`
	Harga            *int   `gorm:"column:harga;not null"`
	KesempatanRemidi *int   `gorm:"column:kesempatan_remidi;not null"`
	Status           bool   `gorm:"column:status;not null;default:true"` // Ubah jadi bool
}

func (Package) TableName() string {
	return "packages"
}
