package address

import "time"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}
// add address
func (s *Service) AddAddress(addr Address) error {
	addr.CreatedAt = time.Now()
	addr.UpdatedAt = time.Now()
	return s.repo.AddAddress(addr)
}

// get all address
func (s *Service) GetUserAddresses(userID int64) ([]Address, error) {
	return s.repo.GetUserAddresses(userID)
}

// get address by id
func (s *Service) GetAddressByID(id int64, userID int64) (*Address, error) {
	return s.repo.GetAddressByID(id, userID)
}

// update address
func (s *Service) UpdateAddress(addr Address) error {
	addr.UpdatedAt = time.Now()
	return s.repo.UpdateAddress(addr)
}
// delete address

func (s *Service) DeleteAddress(id int64, userID int64) error {
	return s.repo.DeleteAddress(id, userID)
}