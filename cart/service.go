package cart

import "time"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// ADD CART
func (s *Service) AddToCart(userID int64, c Cart) error {

	existing, _ := s.repo.GetCartItem(userID, c.ProductID)

	if existing != nil {
		existing.Quantity += c.Quantity
		existing.UpdatedAt = time.Now()
		return s.repo.UpdateCartQuantity(*existing)
	}

	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()

	return s.repo.AddToCart(userID, c)
}

// GET CART
func (s *Service) GetUserCart(userID int64) ([]Cart, error) {
	return s.repo.GetUserCart(userID)
}

// UPDATE CART
func (s *Service) UpdateCart(userID int64, c Cart) error {

	c.UpdatedAt = time.Now()
	return s.repo.UpdateCart(userID, c)
}

// DELETE CART
func (s *Service) DeleteCart(id int64, userID int64) error {
	return s.repo.DeleteCart(id, userID)
}