package routes

import (
	"net/http"

	"ecommerce-go/admin"
	"ecommerce-go/otp"
	"ecommerce-go/user"
)

func RegisterAllRoutes(
	mux *http.ServeMux,
	userHandler *user.Handler,
	otpHandler *otp.Handler,
	adminHandler *admin.Handler,
) {

	user.RegisterUserRoutes(mux, userHandler)
	otp.RegisterOtpRoutes(mux, otpHandler)
	admin.RegisterAdminRoutes(mux, adminHandler)
}
