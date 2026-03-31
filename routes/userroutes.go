package routes

import (
	"net/http"

	"ecommerce-go/otp"
	"ecommerce-go/user"
)

func RegisterUserRoutes(mux *http.ServeMux, userHandler *user.Handler, otpHandler *otp.Handler) {
	mux.HandleFunc("/send-otp", otpHandler.SendOTP)
	mux.HandleFunc("/verify-otp", otpHandler.VerifyOTP)

	// here, login process
	mux.HandleFunc("/users/login", userHandler.LoginUser)
}
