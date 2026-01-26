package login

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}
type UserData struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}
type LoginData struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	User         UserData `json:"user"`
	RedirectTo   string   `json:"redirect_to"`
}

type LoginResponse struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	Data    LoginData `json:"data"`
}


