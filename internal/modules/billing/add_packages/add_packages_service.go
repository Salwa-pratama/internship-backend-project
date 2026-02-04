package add_packages

import (
	"be-wahcah-cbt/internal/modules/billing/list_packages"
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
		return AddPackagesResponse{}, errors.New("remedial chance tidak boleh lebih dari 4")
	}

	// ---------------------------------------------------------
	// 1. PERBAIKAN INPUT (DTO -> Model Pointer)
	// ---------------------------------------------------------
	// Kita harus tampung ke variabel dulu agar bisa diambil alamat memorinya (&)
	priceVal := int(req.Price)        // Konversi int64 -> int
	remedialVal := req.RemedialChance // Sudah int

	pkgModel := &list_packages.Package{
		KodeSku:          req.KodeSKU,
		NamaPaket:        req.PackageName,
		Harga:            &priceVal,    // Ambil alamat memori (Pointer)
		KesempatanRemidi: &remedialVal, // Ambil alamat memori (Pointer)
		Status:           req.Status,   // Pastikan tipe data Status cocok (bool/string)
	}

	pkg, err := s.repo.CreatePackage(pkgModel)
	if err != nil {
		return AddPackagesResponse{}, err
	}

	// ---------------------------------------------------------
	// 2. PERBAIKAN OUTPUT (Model Pointer -> DTO Value)
	// ---------------------------------------------------------
	// Ambil nilai dari pointer (Dereference) dengan aman
	var finalPrice int64
	if pkg.Harga != nil {
		finalPrice = int64(*pkg.Harga) // Ambil value, lalu cast ke int64
	}

	var finalRemidi int
	if pkg.KesempatanRemidi != nil {
		finalRemidi = *pkg.KesempatanRemidi // Ambil value
	}

	data := AddPackagesData{
		ID:             pkg.ID,
		KodeSKU:        pkg.KodeSku,
		PackageName:    pkg.NamaPaket,
		Price:          finalPrice,  // Gunakan variabel hasil dereference
		RemedialChance: finalRemidi, // Gunakan variabel hasil dereference
		Status:         pkg.Status,
	}

	return AddPackagesResponse{
		Status:  "success",
		Message: "Paket berhasil ditambahkan",
		Data:    data,
	}, nil
}
