package main

import (
	"log"
	"net/http"

	"ecommerce-go/admin"
	"ecommerce-go/database"
	"ecommerce-go/otp"
	"ecommerce-go/routes"
	"ecommerce-go/user"
)

func main() {

	db := database.ConnectDB()
	database.CreateTables(db)

	// create admin table into database
	adminRepo := admin.NewRepository(db)
	adminService := admin.NewService(adminRepo)
	adminHandler := admin.NewHandler(adminService)

	otpService := otp.NewService()

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)

	otpHandler := otp.NewHandler(otpService, userService)
	userHandler := user.NewHandler(userService)

	mux := http.NewServeMux()

	routes.RegisterAllRoutes(mux, userHandler, otpHandler, adminHandler)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}