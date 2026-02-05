package login

import "gorm.io/gorm"

// User_Roles
type Role struct {
	gorm.Model
	RoleName string `gorm:"type:varchar(25);not null"`
	SystemRoleName string `gorm:"type:varchar(25);not null"`

	Permissions []Permission `gorm:"foreignKey:RoleID"`
	Participants []Participant `gorm:"foreignKey:RoleID"`
}

// Permision model
type Permission struct {
	gorm.Model
	RoleID     uint
	Permission string `gorm:"type:varchar(50);not null"`

	// Relasi
	Role Role `gorm:"constraint:OnDelete:CASCADE"`
}


// User Model
type User struct {
	gorm.Model
	FirstName     string `gorm:"type:varchar(20);not null"`
	LastName     string `gorm:"type:varchar(20);not null"`
	Email    string `gorm:"unique;type:varchar(100);not null"`
	Username string `gorm:"type:varchar(20);not null"`
	Password string `gorm:"type:varchar(255);not null"`
	IsActive int `gorm:"type:tinyint(1);default:1"`
	PasswordResetToken *string `gorm:"type:longtext;"`
	PasswordResetTokenAt *string `gorm:"type:varchar(20);"`

	// Relations ke table partisipan
	Participants []Participant `gorm:"foreignKey:UserID"`
}

// model participant
type Participant struct {
	gorm.Model
	UserID        uint
	InstitutionID uint
	RoleID        uint
	// relasi ke usr institusi dan role
	User        User        `gorm:"constraint:OnDelete:CASCADE"`
	Institution Institution `gorm:"constraint:OnDelete:CASCADE"`
	Role        Role        `gorm:"constraint:OnDelete:RESTRICT"`
}

// Model Institution
// Dumy untuk testing relasi ke participant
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


// Model Package (untuk billing / stats)
type Package struct {
	gorm.Model
	Name      string `gorm:"type:varchar(100);not null"`
	Status    string `gorm:"type:varchar(20);default:'ACTIVE'"`
	SoldCount int64  `gorm:"default:0"`
}
