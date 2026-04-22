package main

import (
	"log"
	"net/http"

	"ecommerce-go/address"
	"ecommerce-go/admin"
	"ecommerce-go/cart"
	"ecommerce-go/database"
	"ecommerce-go/otp"
	products "ecommerce-go/products"
	"ecommerce-go/routes"
	"ecommerce-go/user"
)

func main() {

	db := database.ConnectDB()
	database.CreateTables(db)

	//  CREATE MUX FIRST
	mux := http.NewServeMux()

	//  ADMIN
	adminRepo := admin.NewRepository(db)
	adminService := admin.NewService(adminRepo)
	adminHandler := admin.NewHandler(adminService)

	//  USER + OTP
	otpService := otp.NewService()

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)

	otpHandler := otp.NewHandler(otpService, userService)
	userHandler := user.NewHandler(userService)

	//  PRODUCTS
	productRepo := products.NewRepository(db)
	productService := products.NewService(productRepo)
	productHandler := products.NewHandler(productService)

	//  ADDRESS
	addrRepo := address.NewRepository(db)
	addrService := address.NewService(addrRepo)

	//  inject userRepo here
	addrHandler := address.NewHandler(addrService, userRepo)

	address.RegisterAddressRoutes(mux, addrHandler)

	//  OTHER ROUTES
	routes.RegisterAllRoutes(
		mux,
		userHandler,
		otpHandler,
		adminHandler,
		productHandler,
	)

	// cart
	cartRepo := cart.NewRepository(db)
	cartService := cart.NewService(cartRepo)
	cartHandler := cart.NewHandler(cartService, userRepo)

	cart.RegisterCartRoutes(mux, cartHandler)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}
