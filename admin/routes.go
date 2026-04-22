package admin

import "net/http"

func RegisterAdminRoutes(mux *http.ServeMux, handler *Handler) {

	mux.Handle("/admin/register", http.HandlerFunc(handler.RegisterAdmin))
	mux.Handle("/admin/login", http.HandlerFunc(handler.LoginAdmin))
}