package services

import (
	"errors"
	"testing"

	"YaskBackend/auth"
	"YaskBackend/dto"
	"YaskBackend/models"
)

type testUserReader struct {
	user models.Users
	err  error
}

func (r testUserReader) ReadByEmail(email string) (models.Users, error) {
	if r.err != nil {
		return models.Users{}, r.err
	}
	if email != r.user.Email {
		return models.Users{}, nil
	}
	return r.user, nil
}

func TestAuthServiceLogin(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	auth.InitSecret()

	repository := testUserReader{
		user: models.Users{
			Id:       42,
			Email:    "member@example.com",
			Password: auth.HashPasswordSHA512("correct-password"),
			IdRole:   2,
		},
	}
	service := InitAuthService(repository)

	response, err := service.Login(dto.LoginRequestDto{
		Email:    "member@example.com",
		Password: "correct-password",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if response.Type != "Bearer" || response.AccessToken == "" || response.ExpiresIn != 900 {
		t.Fatalf("Login() response = %+v", response)
	}
}

func TestAuthServiceLoginRejectsInvalidCredentials(t *testing.T) {
	service := InitAuthService(testUserReader{
		user: models.Users{
			Id:       42,
			Email:    "member@example.com",
			Password: auth.HashPasswordSHA512("correct-password"),
			IdRole:   2,
		},
	})

	_, err := service.Login(dto.LoginRequestDto{
		Email:    "member@example.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want %v", err, ErrInvalidCredentials)
	}
}

func TestAuthServiceLoginPropagatesRepositoryError(t *testing.T) {
	repositoryError := errors.New("database unavailable")
	service := InitAuthService(testUserReader{err: repositoryError})

	_, err := service.Login(dto.LoginRequestDto{
		Email:    "member@example.com",
		Password: "password",
	})
	if !errors.Is(err, repositoryError) {
		t.Fatalf("Login() error = %v, want %v", err, repositoryError)
	}
}
