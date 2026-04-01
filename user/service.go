package user

import (
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		Repo: repo,
	}
}

// Register user
func (s *Service) RegisterUser(user *User) error {

	// ✅ trim input
	user.Email = strings.TrimSpace(user.Email)
	user.Password = strings.TrimSpace(user.Password)

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password")
	}

	user.Password = string(hashedPassword)

	return s.Repo.CreateUser(user)
}

// Login user
func (s *Service) LoginUser(email, password string) (*User, error) {

	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)

	user, err := s.Repo.GetUserByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("error fetching user")
	}

	if user == nil {
		return nil, fmt.Errorf("user not registered, please register first")
	}

	// Compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("incorrect password")
	}

	// ❗ remove password before returning
	user.Password = ""

	return user, nil
}
