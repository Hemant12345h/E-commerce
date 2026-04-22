package admin

import (
	"errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) RegisterAdmin(admin *Admin) error {
	return s.repo.CreateAdmin(admin)
}

func (s *Service) LoginAdmin(email, password string) (*Admin, error) {

	admin, err := s.repo.GetAdminByEmail(email)
	if err != nil {
		return nil, errors.New("admin not found")
	}

	if admin.Password != password {
		return nil, errors.New("invalid password")
	}

	return admin, nil
}