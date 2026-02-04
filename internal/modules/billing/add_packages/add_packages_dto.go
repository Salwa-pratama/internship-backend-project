package add_packages

type AddPackagesRequest struct {
	KodeSKU            string `json:"kode_sku" validate:"required,min=1,max=50"`
	PackageName    string `json:"package_name" validate:"required,min=2,max=100"`
	Price          int64  `json:"price" validate:"required,gte=0"`
	RemedialChance int    `json:"remedial_chance" validate:"required,gte=0,lte=4"`
	Status           bool   `json:"status" validate:"required"`
	//Status         bool `json:"status" validate:"required,oneof=active inactive"`
}

type AddPackagesData struct {
	ID             uint   `json:"id"`
	KodeSKU            string `json:"Kodesku"`
	PackageName    string `json:"package_name"`
	Price          int64  `json:"price"`
	RemedialChance int    `json:"remedial_chance"`
	Status         bool `json:"status"`
}

type AddPackagesResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    AddPackagesData `json:"data"`
}
