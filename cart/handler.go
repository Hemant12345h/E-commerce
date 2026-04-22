package cart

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

// ADD CART
func (h *Handler) AddToCartHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var c Cart
	json.NewDecoder(r.Body).Decode(&c)

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	err := h.service.AddToCart(int64(userData.ID), c)
	if err != nil {
		http.Error(w, "failed", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "product added to cart",
	})
}

// GET CART
func (h *Handler) GetCartHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	data, _ := h.service.GetUserCart(int64(userData.ID))

	if data == nil {
		data = []Cart{}
	}

	grandTotal := 0
	for _, item := range data {
		grandTotal += item.Total
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"cart":        data,
		"grand_total": grandTotal,
	})
}

// UPDATE CART
func (h *Handler) UpdateCartHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var c Cart
	json.NewDecoder(r.Body).Decode(&c)

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	err := h.service.UpdateCart(int64(userData.ID), c)
	if err != nil {
		http.Error(w, "update failed", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "cart updated",
	})
}

// DELETE CART
func (h *Handler) DeleteCartHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	idParam := r.URL.Query().Get("id")
	id, _ := strconv.ParseInt(idParam, 10, 64)

	value := r.Context().Value(middleware.UserKey)
	email := value.(string)

	userData, _ := h.userRepo.GetUserByEmail(email)

	err := h.service.DeleteCart(id, int64(userData.ID))
	if err != nil {
		http.Error(w, "delete failed", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "cart item deleted",
	})
}

// test change
