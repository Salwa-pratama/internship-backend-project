package edit_packages

import (
	"time"

	"gorm.io/gorm"
)

// Package represents a billing package in the system
type Package struct {
	KodeSKU          string         `gorm:"primaryKey;column:kode_sku;type:varchar(25)" json:"kode_sku"`
	NamaPaket        string         `gorm:"column:nama_paket;type:varchar(25)" json:"nama_paket"`
	Harga            int            `gorm:"column:harga;type:int" json:"harga"`
	KesempatanRemidi int            `gorm:"column:kesempatan_remidi;type:int" json:"kesempatan_remidi"`
	Status           string         `gorm:"column:status;type:varchar(25)" json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// TableName specifies the table name for Package model
func (Package) TableName() string {
	return "packages"
}
