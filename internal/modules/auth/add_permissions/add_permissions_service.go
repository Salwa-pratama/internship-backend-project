package add_permissions

import "errors"

type Service interface {
	GetPermissions(limit int, search string) (*PermissionResponse, error)
	CreatePermission(req CreatePermissionRequest) (*CreatePermissionResponse, error)
}

type service struct {
	repo Repository
}

func NewPermissionService(repo Repository) Service {
	return &service{repo}
}

func (s *service) GetPermissions(limit int, search string) (*PermissionResponse, error) {
	data, total, err := s.repo.FindPermissions(limit, search)
	if err != nil {
		return nil, errors.New("failed get permissions")
	}

	item := PermissionItem{
		Role:       RoleDTO{},
		Permission: []string{},
	}

	if len(data) > 0 {
		p := data[0]

		var perms []string
		for _, d := range data {
			if d.Role.ID == p.Role.ID {
				perms = append(perms, d.Permission)
			}
		}

		item = PermissionItem{
			Role: RoleDTO{
				ID:             p.Role.ID,
				RoleName:       p.Role.RoleName,
				SystemRoleName: p.Role.SystemRoleName,
			},
			Permission: perms,
		}
	}

	meta := MetaResponse{
		CurrentPage: 1,
		TotalPages: func() int {
			if total > 0 {
				return 1
			}
			return 0
		}(),
		TotalItems: int(total),
		Limit:      limit,
	}

	return &PermissionResponse{
		Data: item,
		Meta: meta,
	}, nil
}

func (s *service) CreatePermission(req CreatePermissionRequest) (*CreatePermissionResponse, error) {
	if err := s.repo.CreatePermission(req.RoleID, req.Permission); err != nil {
		return nil, errors.New("failed create permission")
	}

	return &CreatePermissionResponse{
		Status:  "success",
		Message: "permission created successfully",
	}, nil
}
