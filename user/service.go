package user

import (
	"fmt"

	//"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		Repo: repo,
	}
}

func (s *Service) RegisterUser(user *User) error {
	return s.Repo.CreateUser(user)
}


func (s *Service) LoginUser(email, password string) (*User, error) {

	user, err := s.Repo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	// ❌ User not found
	if user == nil {
		return nil, fmt.Errorf("user not registered, please register first")
	}

	// ❌ Password mismatch (simple compare)
	if user.Password != password {
		return nil, fmt.Errorf("incorrect password")
	}

	return user, nil
}