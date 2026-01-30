package packages


import "gorm.io/gorm"


type Repository interface {
Create(pkg Package) error
}


type repository struct {
db *gorm.DB
}


func NewPaketRepository(db *gorm.DB) Repository {
return &repository{db}
}


func (r *repository) Create(pkg Package) error {
return r.db.Create(&pkg).Error
}