package stats_packages

import "errors"

type Service interface {
	GetPackageStats() (*PackageStatisticsResponse, error)
}

type service struct {
	repo StatsRepository
}

func NewService(repo StatsRepository) Service {
	return &service{repo: repo}
}

func (s *service) GetPackageStats() (*PackageStatisticsResponse, error) {
	total, err := s.repo.CountAll()
	if err != nil {
		return nil, errors.New("gagal mengambil total paket")
	}

	active, err := s.repo.CountActive()
	if err != nil {
		return nil, errors.New("gagal mengambil paket aktif")
	}

	sold, err := s.repo.SumSoldCount()
	if err != nil {
		return nil, errors.New("gagal mengambil total penjualan paket")
	}

	return &PackageStatisticsResponse{
		TotalPackages:  total,
		ActivePackages: active,
		TotalSoldCount: sold,
	}, nil
}
