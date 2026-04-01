package otp

import "net/http"

func RegisterOtpRoutes(mux *http.ServeMux, otpHandler *Handler) {

	mux.HandleFunc("/send-otp", otpHandler.SendOTP)
	mux.HandleFunc("/verify-otp", otpHandler.VerifyOTP)

}