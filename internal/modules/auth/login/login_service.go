package login

import (
	"be-wahcah-cbt/internal/models"
	"be-wahcah-cbt/internal/util"
	"errors"
	"fmt"
	"time"
)

type Service interface {
	Authenticate(req LoginRequest) (*LoginResponse, error)
	RegisterUser(email, password string) error // Helper buat bikin user
	CreateRefreshToken(req RefreshTokenRequest) (*RefreshTokenResponse, error)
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

	role, errRole := s.repo.FindRole(user.ID)
	if errRole != nil {
		return nil, errors.New("cannot find user role")
	}

	// Revoke / hapus user session sebelumnya
	_= s.repo.DeleteSessionByUserID(user.ID)
	rawRefreshToken, err := util.GenerateRefreshToken()
	if err != nil {
		return nil, errors.New("failed generate refresh token")
	}
	// Untuk keperluan debugging
	// fmt.Println("Token Tidak terhash : ",rawRefreshToken)
	hashedRefreshToken := util.HashToken(rawRefreshToken)
	// fmt.Println("Refresh Token ter hash : ",hashedRefreshToken)

	newSession := &models.UserSession{
		UserID:       user.ID,
		RefreshToken: hashedRefreshToken,
		UserAgent:    req.UserAgent, // Dari DTO
		IpAddress:    req.IpAddress, // Dari DTO
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour).Unix(),
		IsRevoked:    false,
	}

	savedSession, errSession := s.repo.CreateSession(newSession)
	if errSession != nil {
		return nil, errors.New("failed to create login session")
	}

	accessToken, err := util.GenerateToken(user.ID, savedSession.ID)
	if err != nil {
		return nil, errors.New("failed generate access token")
	}

	name := user.FirstName + " " + user.LastName
	userData := UserData{
		Id:   user.ID,
		Name: name,
		Role: RoleDTO{
			ID:             role.ID,
			RoleName:       role.RoleName,
			SystemRoleName: role.SystemRoleName,
		},

	}

	loginData := LoginData{
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
		User:         userData,
	}

	var redirectTo string
	switch userData.Role.SystemRoleName {
	case "ADMIN":
		redirectTo = "/dashboard/admin"
	case "PROKTOR":
		redirectTo = "/dashboard/proktor"
	case "CHAIRMAN":
		redirectTo = "/dashboard/chairman"
	case "STUDENT":
		redirectTo = "/dashboard/student"
	default:
		return nil, errors.New("invalid role assignment")
	}

	return &LoginResponse{
		Status:     "success",
		Message:    "Berhasil Login",
		Data:       loginData,
		RedirectTo: redirectTo,
	}, nil
}

func (s *service) RegisterUser(email, password string) error {
	hashed, _ := util.HashPassword(password)
	user := models.User{Email: email, Password: hashed}
	return s.repo.CreateUser(&user)
}

// Refres token service (Bussiness Logic)
func (s *service) CreateRefreshToken(req RefreshTokenRequest) (*RefreshTokenResponse, error) {

	hashedToken := util.HashToken(req.RefreshToken)
	fmt.Println("Hasil Cecked hash baru : ",hashedToken)
	// Cari session
	session, err := s.repo.FindByRefreshToken(hashedToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Cek revoked
	if session.IsRevoked {
		return nil, errors.New("refresh token revoked")
	}

	// Cek expired
	if time.Now().Unix() > session.ExpiresAt {
		return nil, errors.New("refresh token expired")
	}

	// Generate refresh token baru (rotation)
	newRefreshToken, err := util.GenerateRefreshToken()
	if err != nil {
		return nil, errors.New("failed generate refresh token")
	}

	newHashed := util.HashToken(newRefreshToken)
	newExpiry := time.Now().Add(7 * 24 * time.Hour).Unix()

	// Update session
	err = s.repo.UpdateRefreshToken(hashedToken, newHashed, newExpiry)
	// Untuk keperluan debug
	// fmt.Println("isi error : ", err)

	if err != nil {
		return nil, errors.New("Failed refresh, invalid refresh token")
	}


	// Generate access token pakai userID + sessionID
	accessToken, err := util.GenerateToken(session.UserID, session.ID)
	if err != nil {
		return nil, errors.New("failed generate access token")
	}

	return &RefreshTokenResponse{
		Status:  "success",
		Message: "Refresh token berhasil diperbarui",
		Data: RefreshTokenData{
			AccessToken:  accessToken,
			RefreshToken: newRefreshToken,
			TokenType:    "Bearer",
			Expires_in:   newExpiry,
		},
	}, nil
}



