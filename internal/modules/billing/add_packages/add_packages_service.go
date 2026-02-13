package add_packages

import (
	"be-wahcah-cbt/internal/models"
	"errors"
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
		return AddPackagesResponse{}, errors.New("Remidi tidak boleh lebih dari 4")
	}

	statusBool := false
	if req.Status == 1 {
		statusBool = true
	}
	priceVal := int(req.Price)
	remedialVal := req.RemedialChance

	pkgModel := &models.Package{
		KodeSku:          req.KodeSKU,
		NamaPaket:        req.PackageName,
		Harga:            &priceVal,
		KesempatanRemidi: &remedialVal,
		Status:           statusBool,
	}

	_, err := s.repo.CreatePackage(pkgModel)
	if err != nil {
		return AddPackagesResponse{}, err
	}

	return AddPackagesResponse{
		Status:  "success",
		Message: "Paket berhasil ditambahkan",
	}, nil
}
