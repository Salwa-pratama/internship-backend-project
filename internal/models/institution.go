package models

import "gorm.io/gorm"

type Institution struct {
	gorm.Model
	Name     string `gorm:"type:varchar(100);not null"`
	Category string `gorm:"type:varchar(50)"`
	Alamat   string `gorm:"type:varchar(255)"`
	Logo     string `gorm:"type:varchar(255)"`
	NomorWa  string `gorm:"type:varchar(25)"`
	Status   string `gorm:"type:varchar(25)"`

	// relasi
	Participants []Participant `gorm:"foreignKey:InstitutionID"`
}
