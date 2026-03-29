package otp

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	Service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) SendOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	h.Service.SendOTP(req.Email)
	w.Write([]byte("OTP sent"))
}

func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	if !h.Service.VerifyOTP(req.Email, req.OTP) {
		http.Error(w, "Invalid OTP", http.StatusUnauthorized)
		return
	}

	w.Write([]byte("OTP verified"))
}