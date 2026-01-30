package packages

type Service interface {
	GetAll() ([]PackageResponse, error)
}
type service struct {
	repo Repository
}
func NewPackagesService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetAll() ([]PackageResponse, error) {
	items, err := s.repo.FindAll()
	if err != nil {
		return  nil, err
	}
	out := make([]PackageResponse, 0, len(items))
	for _, p := range items{
		out = append(out, PackageResponse{
			KodeSku: p.KodeSku,
			NamaPaket: p.NamaPaket,
			Harga: p.Harga,
			KesempatanRemidi: p.KesempatanRemidi,
			Status: p.Status,
		})
	}
	return  out, nil
}
