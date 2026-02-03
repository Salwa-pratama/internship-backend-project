<<<<<<< HEAD
package login

import (
	"be-wahcah-cbt/internal/util"
	"errors"
)

type Service interface {
	Authenticate(req LoginRequest) (*LoginResponse, error)
	RegisterUser(email, password string) error // Helper buat bikin user
}

type service struct {
	repo Repository
}

func NewLoginService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Authenticate(req LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	if !util.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}
	name := user.FirstName + " " + user.LastName

	role, errrole := s.repo.FindRole(user.ID)
	if errrole != nil {
		return nil, errors.New("Cannot Find User")
	}

	userData := UserData {
		Id: user.ID,
		Name: name,
		Role: RoleDTO{
			ID: role.ID,
			RoleName: role.RoleName,
			SystemRoleName: role.SystemRoleName,
		},	
	}
	refreshToken, err := util.GenerateRefreshToken()
	token, err := util.GenerateToken(user.ID)
	if err != nil {
	return nil, errors.New("failed generate token")
	}

	loginData := LoginData {
		AccessToken: token,
		RefreshToken: refreshToken,
		User: userData,
	}

	var redirect_to string
	switch userData.Role.SystemRoleName {
	case "ADMIN":
		redirect_to = "/dashboard/admin"
	case "PROKTOR":
		redirect_to = "/dashboard/proktor"
	case "CHAIRMAN":
		redirect_to = "/dashboard/chairman"
	case "STUDENT":
		redirect_to = "/dashboard/student"
	default :
		return nil, errors.New("Invalid Role")
	}

	return &LoginResponse{
		Status: "succes",
		Message: "Berhasil Login",
		Data: loginData,RedirectTo:
		redirect_to}, nil
}

func (s *service) RegisterUser(email, password string) error {
	hashed, _ := util.HashPassword(password)
	user := User{Email: email, Password: hashed}
	return s.repo.CreateUser(&user)
}
=======
package login

import (
	"be-wahcah-cbt/internal/util"
	"errors"
)

type Service interface {
	Authenticate(req LoginRequest) (*LoginResponse, error)
	RegisterUser(email, password string) error // Helper buat bikin user
}

type service struct {
	repo Repository
}

func NewLoginService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Authenticate(req LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	if !util.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}
	name := user.FirstName + " " + user.LastName

	role, errrole := s.repo.FindRole(user.ID)
	if errrole != nil {
		return nil, errors.New("Cannot Find User")
	}
	userData := UserData {
		Id: user.ID,
		Name: name,
		Role: RoleDTO{
			ID: role.ID,
			RoleName: role.RoleName,
			SystemRoleName: role.SystemRoleName,
		},
	}
	token, err := util.GenerateToken(user.ID)
	if err != nil {
	return nil, errors.New("failed generate token")
	}

	loginData := LoginData {
		AccessToken: token,
		RefreshToken: "",
		User: userData,
	}
	var redirect_to string
	switch userData.Role.SystemRoleName {
	case "ADMIN":
		redirect_to = "/dashboard/admin"
	case "PROKTOR":
		redirect_to = "/dashboard/proktor"
	case "CHAIRMAN":
		redirect_to = "/dashboard/chairman"
	case "STUDENT":
		redirect_to = "/dashboard/student"
	default :
		return nil, errors.New("Invalid Role")
	}
	return &LoginResponse{
		Status: "succes",
		Message: "Berhasil Login",
		Data: loginData,RedirectTo:
		redirect_to}, nil
}



func (s *service) RegisterUser(email, password string) error {
	hashed, _ := util.HashPassword(password)
	user := User{Email: email, Password: hashed}
	return s.repo.CreateUser(&user)
}
>>>>>>> origin/main
