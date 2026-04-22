package products

import "time"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

//  CREATE PRODUCT
func (s *Service) CreateProduct(name, description string, price int) error {

	product := Product{
		Name:        name,
		Description: description,
		Price:       price,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return s.repo.AddProduct(product)
}

//  UPDATE PRODUCT (FIXED)
func (s *Service) UpdateProduct(id int, name, description string, price int) error {

	product := Product{
		Name:        name,
		Description: description,
		Price:       price,
		UpdatedAt:   time.Now(),
	}

	return s.repo.UpdateProduct(id, product)
}
func (s *Service) GetAllProducts() ([]Product, error) {
	return s.repo.GetAllProducts()
}
func (s *Service) DeleteProduct(id int) error {
	return s.repo.DeleteProduct(id)
}