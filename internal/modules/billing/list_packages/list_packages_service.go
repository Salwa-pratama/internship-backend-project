package list_packages

import "math"

type Service interface {
	GetList(req ListPackagesRequest) (ListPackagesResponse, error)
}

type service struct {
	repo Repository
}

func ListPackagesService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetList(req ListPackagesRequest) (ListPackagesResponse, error) {
	// default pagination
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit

	// total data (buat meta.total_items)
	totalItems, err := s.repo.Count(req.NamaPaket, req.Status)
	if err != nil {
		return ListPackagesResponse{}, err
	}

	// ambil data page sesuai limit/offset
	items, err := s.repo.FindList(req.NamaPaket, req.Status, req.Limit, offset)
	if err != nil {
		return ListPackagesResponse{}, err
	}

	// mapping entity -> response DTO
	data := make([]PackageResponse, 0, len(items))
	for _, p := range items {
		// 1. Handle Harga (Pointer to Value)
		var harga int
		if p.Harga != nil {
			harga = *p.Harga // Ambil nilainya jika tidak nil
		}

		// 2. Handle KesempatanRemidi (Pointer to Value)
		var remidi int
		if p.KesempatanRemidi != nil {
			remidi = *p.KesempatanRemidi
		}

		data = append(data, PackageResponse{
			KodeSku:          p.KodeSku,
			NamaPaket:        p.NamaPaket,
			Harga:            harga,  // Masukkan variabel int yang sudah aman
			KesempatanRemidi: remidi, // Masukkan variabel int yang sudah aman
			Status:           p.Status,
		})
	}

	// hitung total pages (ceil)
	totalPages := 0
	if req.Limit > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(req.Limit)))
	}

	return ListPackagesResponse{
		Data: data,
		Meta: Meta{
			CurrentPage: req.Page,
			TotalPages:  totalPages,
			TotalItems:  int(totalItems),
			Limit:       req.Limit,
		},
		Status: "success",
	}, nil
}
