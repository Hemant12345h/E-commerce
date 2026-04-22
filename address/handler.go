package address

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecommerce-go/middleware"
	"ecommerce-go/user"
)

type Handler struct {
	service  *Service
	userRepo *user.Repository
}

func NewHandler(service *Service, userRepo *user.Repository) *Handler {
	return &Handler{
		service:  service,
		userRepo: userRepo,
	}
}

func (h *Handler) AddAddressHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var addr Address

	err := json.NewDecoder(r.Body).Decode(&addr)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	value := r.Context().Value(middleware.UserKey)
	if value == nil {
		http.Error(w, "Login required", http.StatusUnauthorized)
		return
	}

	email := value.(string)

	userData, err := h.userRepo.GetUserByEmail(email)
	if err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	addr.UserID = int64(userData.ID)

	err = h.service.AddAddress(addr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Address added successfully",
	})
}

// get all address
func (h *Handler) GetAllAddressHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	addresses, err := h.service.GetUserAddresses(int64(userData.ID))
	if err != nil {
		http.Error(w, "failed to fetch address", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"addresses": addresses,
	})
}

// get address by id

func (h *Handler) GetSingleAddressHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	idParam := r.URL.Query().Get("id")

	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		http.Error(w, "Invalid id", 400)
		return
	}

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, err := h.userRepo.GetUserByEmail(email)
	if err != nil {
		http.Error(w, "User not found", 401)
		return
	}

	address, err := h.service.GetAddressByID(id, int64(userData.ID))
	if err != nil {
		http.Error(w, "Address not found", 404)
		return
	}

	json.NewEncoder(w).Encode(address)
}

// update address
func (h *Handler) UpdateAddressHandler(w http.ResponseWriter, r *http.Request) {

	var addr Address
	json.NewDecoder(r.Body).Decode(&addr)

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	addr.UserID = int64(userData.ID)

	err := h.service.UpdateAddress(addr)
	if err != nil {
		http.Error(w, "failed to update", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Address updated",
	})
}

// delete address
func (h *Handler) DeleteAddressHandler(w http.ResponseWriter, r *http.Request) {

	idParam := r.URL.Query().Get("id")

	id, _ := strconv.ParseInt(idParam, 10, 64)

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	err := h.service.DeleteAddress(id, int64(userData.ID))
	if err != nil {
		http.Error(w, "failed to delete", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Address deleted",
	})
}
