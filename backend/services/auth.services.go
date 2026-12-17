package services

import (
	"errors"
	"strconv"

	"YaskBackend/auth"
	"YaskBackend/dto"
	"YaskBackend/models"
)

var ErrInvalidCredentials = errors.New("identifiants invalides")

type UserReader interface {
	ReadByEmail(email string) (models.Users, error)
}

type AuthService struct {
	usersRepository UserReader
}

func InitAuthService(usersRepository UserReader) *AuthService {
	return &AuthService{usersRepository: usersRepository}
}

func (s *AuthService) Login(data dto.LoginRequestDto) (*dto.LoginResponseDto, error) {
	if data.Email == "" || data.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.usersRepository.ReadByEmail(data.Email)
	if err != nil {
		return nil, err
	}
	if user.Id == 0 || !auth.CheckPasswordHash(data.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := auth.GenerateToken(strconv.Itoa(user.Id), strconv.Itoa(user.IdRole))
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponseDto{
		Type:        "Bearer",
		AccessToken: token,
		ExpiresIn:   900,
	}, nil
}
