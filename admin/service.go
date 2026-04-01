package admin

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

// Create Admin
func (s *Service) RegisterAdmin(admin *Admin) error {

	admin.Email = strings.TrimSpace(admin.Email)
	admin.Password = strings.TrimSpace(admin.Password)

	// for, if admin already exists
	existing, _ := s.Repo.GetAdminByEmail(admin.Email)
	if existing != nil {
		return fmt.Errorf("admin already exists")
	}

	// hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin.Password = string(hash)

	return s.Repo.CreateAdmin(admin)
}

var SECRET_KEY = []byte("mysecretkey")

func GenerateToken(admin *Admin) (string, error) {

	claims := jwt.MapClaims{
		"id":    admin.ID,
		"email": admin.Email,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(SECRET_KEY)
}

// Login Admin
func (s *Service) LoginAdmin(email, password string) (*Admin, error) {

	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)

	admin, err := s.Repo.GetAdminByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("error fetching admin")
	}

	if admin == nil {
		return nil, fmt.Errorf("admin not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("incorrect password")
	}

	admin.Password = ""
	return admin, nil
}
