package packages


type Service interface {
Create(req CreatePackageRequest) (Package, error)
}


type service struct {
repo Repository
}


func NewPaketService(repo Repository) Service {
return &service{repo}
}

func (s *service) Create(req CreatePackageRequest) (Package, error) {
	pkg := Package{
		KodeSKU: req.KodeSKU,
		NamaPaket: req.NamaPaket,
		Harga: req.Harga,
		KesempatanRemidi: req.KesempatanRemidi,
		Status: req.Status,
	}


	err := s.repo.Create(pkg)
	return pkg, err
}