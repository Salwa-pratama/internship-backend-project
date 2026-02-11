package permissions

type RoleDTO struct {
	ID             uint   `json:"id_role"`
	RoleName       string `json:"role_name"`
	SystemRoleName string `json:"system_role_name"`
}

type PermissionItem struct {
	Role       RoleDTO `json:"role"`
	Permission []string  `json:"permission"`
}

type MetaResponse struct {
	CurrentPage int `json:"current_page"`
	TotalPages  int `json:"total_pages"`
	TotalItems  int `json:"total_items"`
	Limit       int `json:"limit"`
}

type PermissionResponse struct {
	Data    PermissionItem `json:"data"`
	Meta    MetaResponse   `json:"meta"`
}

type CreatePermissionRequest struct {
	RoleID     uint   `json:"role_id" validate:"required"`
	Permission string `json:"permission" validate:"required"`
}

type CreatePermissionResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}