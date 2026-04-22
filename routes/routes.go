package routes

import (
	"net/http"

	"ecommerce-go/admin"
	"ecommerce-go/otp"
	products "ecommerce-go/products"
	"ecommerce-go/user"
)

func RegisterAllRoutes(
	mux *http.ServeMux,
	userHandler *user.Handler,
	otpHandler *otp.Handler,
	adminHandler *admin.Handler,
	productHandler *products.Handler,
) {

	user.RegisterUserRoutes(mux, userHandler)
	otp.RegisterOtpRoutes(mux, otpHandler)
	admin.RegisterAdminRoutes(mux, adminHandler)

	//  Product routes
	products.RegisterProductRoutes(mux, productHandler)
}
