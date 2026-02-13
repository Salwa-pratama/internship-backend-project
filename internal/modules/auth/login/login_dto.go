package login

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`

	UserAgent string `json:"-"`
	IpAddress string `json:"-"`
}

type RoleDTO struct {
	ID             uint   `json:"id_role"`
	RoleName       string `json:"role_name"`
	SystemRoleName string `json:"system_role_name"`
}

type UserData struct {
	Id   uint    `json:"id"`
	Name string  `json:"name"`
	Role RoleDTO `json:"role"`
}
type LoginData struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	User         UserData `json:"user"`
}

type LoginResponse struct {
	Status     string    `json:"status"`
	Message    string    `json:"message"`
	Data       LoginData `json:"data"`
	RedirectTo string    `json:"redirect_to"`
}

// Refresh Token Data Tranfer Object
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshTokenData struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	Expires_in   int64  `json:"expires_in"`
}

type RefreshTokenResponse struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    RefreshTokenData `json:"data"`
}
