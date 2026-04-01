package user

import "net/http"

func RegisterUserRoutes(mux *http.ServeMux, userHandler *Handler) {

	mux.HandleFunc("/users/login", userHandler.LoginUser)
	mux.HandleFunc("/users/register", userHandler.RegisterUser)

}
