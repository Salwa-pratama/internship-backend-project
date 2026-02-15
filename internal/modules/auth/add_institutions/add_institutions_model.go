package add_institutions

import "time"

type Institution struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:25;not null"`
	Category  string    `gorm:"size:25;not null"`
	Alamat    string    `gorm:"size:25;not null"`
	Logo      string    `gorm:"size:250"`
	NoWA      string    `gorm:"size:25"`
	Status    string    `gorm:"size:25"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Participant struct {
	ID            uint `gorm:"primaryKey"`
	UserID        uint
	InstitutionID uint
	RoleID        uint
}

type Role struct {
	ID             uint   `gorm:"primaryKey"`
	RoleName       string `gorm:"size:25"`
	SystemRoleName string `gorm:"size:25"`
}
