package user

import (
	"ecommerce-go/otp"
	"errors"
)

type Service struct {
	Repo       *Repository
	OtpService *otp.Service
}

func NewService(repo *Repository, otpService *otp.Service) *Service {
	return &Service{
		Repo:       repo,
		OtpService: otpService,
	}
}

func (s *Service) RegisterUser(user *User) error {
	if !s.OtpService.IsVerified(user.Email) {
		return errors.New("email not verified")
	}

	return s.Repo.CreateUser(user)
}

	