package add_packages

import (
	"errors"
	"sync"
)


type Repository interface {
	CreatePackage(req AddPackagesRequest) (*PackageResult, error)
}


type PackageResult struct {
	ID             uint
	KodeSKU        string
	PackageName    string
	Price          int64
	RemedialChance int
	Status         string
}

type MockRepository struct {
	mu sync.Mutex

	nextID uint
	items  map[string]*PackageResult // key: SKU

	CreateErr error

	CreateFn func(req AddPackagesRequest) (*PackageResult, error)
}

func NewAddPackagesRepositoryMock() *MockRepository {
	return &MockRepository{
		nextID: 1,
		items:  make(map[string]*PackageResult),
	}
}

func (m *MockRepository) GetBySKU(sku string) (*PackageResult, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[sku]
	return it, ok
}


func (m *MockRepository) CreatePackage(req AddPackagesRequest) (*PackageResult, error) {
	if m.CreateFn != nil {
		return m.CreateFn(req)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.CreateErr != nil {
		return nil, m.CreateErr
	}

	if _, exists := m.items[req.KodeSKU]; exists {
		return nil, errors.New("sku already exists")
	}

	res := &PackageResult{
		ID:             m.nextID,
		KodeSKU:        req.KodeSKU,
		PackageName:    req.PackageName,
		Price:          req.Price,
		RemedialChance: req.RemedialChance,
		Status:         req.Status,
	}
	m.nextID++

	m.items[req.KodeSKU] = res
	return res, nil
}
