package otp

import (
	"encoding/json"
	"net/http"

	"ecommerce-go/user"
)

type Handler struct {
	Service     *Service
	UserService *user.Service
}

func NewHandler(service *Service, userService *user.Service) *Handler {
	return &Handler{
		Service:     service,
		UserService: userService,
	}
}

// Send OTP
func (h *Handler) SendOTP(w http.ResponseWriter, r *http.Request) {
	var userData map[string]interface{}

	err := json.NewDecoder(r.Body).Decode(&userData)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = h.Service.SendOTP(userData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte("OTP sent"))
}

// Verify OTP and register user
func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	userData, err := h.Service.VerifyOTP(req.Email, req.OTP)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// safe extraction
	name, _ := userData["name"].(string)
	email, _ := userData["email"].(string)
	phone, _ := userData["phone"].(string)
	password, _ := userData["password"].(string)

	user := &user.User{
		Name:     name,
		Email:    email,
		Phone:    phone,
		Password: password,
	}

	err = h.UserService.RegisterUser(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("User registered successfully"))
}