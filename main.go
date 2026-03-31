package main

import (
	"log"
	"net/http"

	"ecommerce-go/database"
	"ecommerce-go/otp"
	"ecommerce-go/routes"
	"ecommerce-go/user"
)

func main() {

	db := database.ConnectDB()
	database.CreateTables(db)

	otpService := otp.NewService()

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)

	otpHandler := otp.NewHandler(otpService, userService)
	userHandler := user.NewHandler(userService)

	mux := http.NewServeMux()
	routes.RegisterUserRoutes(mux, userHandler, otpHandler)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}