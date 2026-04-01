package admin

import "net/http"

func RegisterAdminRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("/admin/register", handler.RegisterAdmin)
	mux.HandleFunc("/admin/login", handler.LoginAdmin)
}
