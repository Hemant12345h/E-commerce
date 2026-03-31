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

// here send the otp with the user all data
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

//  Verify OTP and auto save user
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

	// convert map → struct
	user := &user.User{
		Name:     userData["name"].(string),
		Email:    userData["email"].(string),
		Phone:    userData["phone"].(string),
		Password: userData["password"].(string),
		
	}

	//  Save user in DB
	err = h.UserService.RegisterUser(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("User registered successfully"))
}
