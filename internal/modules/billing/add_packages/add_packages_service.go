package add_packages

import (
	"errors"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
)

type Service interface {
	AddPackage(req AddPackagesRequest) (AddPackagesResponse, error)
}

type service struct {
	repo Repository
}

func NewAddPackagesService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) AddPackage(req AddPackagesRequest) (AddPackagesResponse, error) {
	if req.RemedialChance > 4 {
		return AddPackagesResponse{}, errors.New("remedial chance tidak boleh lebih dari 4")
	}

	pkgModel := &list_packages.Package{
		KodeSku:          req.KodeSKU,
		NamaPaket:        req.PackageName,
		Harga:            int(req.Price),
		KesempatanRemidi: req.RemedialChance,
		Status:           req.Status,
	}

	pkg, err := s.repo.CreatePackage(pkgModel)
	if err != nil {
		return AddPackagesResponse{}, err
	}

	data := AddPackagesData{
		ID:             pkg.ID,
		KodeSKU:        pkg.KodeSku,
		PackageName:    pkg.NamaPaket,
		Price:          int64(pkg.Harga),
		RemedialChance: pkg.KesempatanRemidi,
		Status:         pkg.Status,
	}
	// data := AddPackagesData{
	// 	ID:             pkg.ID,
	// 	KodeSKU:        pkg.KodeSKU,
	// 	PackageName:    pkg.PackageName,
	// 	Price:          pkg.Price,
	// 	RemedialChance: pkg.RemedialChance,
	// 	Status:         pkg.Status,
	// }

	return AddPackagesResponse{
		Status:  "success",
		Message: "Paket berhasil ditambahkan",
		Data:    data,
	}, nil
}
