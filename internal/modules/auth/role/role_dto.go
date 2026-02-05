package role

type MetaData struct {
	CurrentPage int `json:"current_page"`
	TotalPages  int `json:"total_pages"`
	TotalItems  int `json:"total_items"`
	Limit       int `json:"limit"`
}

type RoleListDTO struct {
	ID             uint   `json:"id"`
	RoleName       string `json:"role_name"`
	SystemRoleName string `json:"system_role_name"`
}

type RoleResponse[T RoleListDTO] struct {
	Data []T      `json:"data"`
	Meta MetaData `json:"meta"`
}
