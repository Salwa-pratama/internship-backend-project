package role

import (
	"math"
)

type RoleService interface {
	GetRoles(search string, page, limit int) (RoleResponse[RoleListDTO], error)
}

type roleService struct {
	repo RoleRepository
}

func NewRoleService(repo RoleRepository) RoleService {
	return &roleService{repo: repo}
}

func (s *roleService) GetRoles(
	search string,
	page, limit int,
) (RoleResponse[RoleListDTO], error) {

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	roles, totalItems, err := s.repo.FindAll(search, limit, offset)
	if err != nil {
		return RoleResponse[RoleListDTO]{}, err
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))

	return RoleResponse[RoleListDTO]{
		Data: roles,
		Meta: MetaData{
			CurrentPage: page,
			TotalPages:  totalPages,
			TotalItems:  int(totalItems),
			Limit:       limit,
		},
	}, nil
}
