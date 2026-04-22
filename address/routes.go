package address

import (
	"ecommerce-go/middleware"
	"net/http"
)

func RegisterAddressRoutes(mux *http.ServeMux, handler *Handler) {

	mux.Handle("/address/add",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.AddAddressHandler),
		),
	)
	// get all address
	mux.Handle("/address/all",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.GetAllAddressHandler),
		),
	)

	// get address by single id

	mux.Handle("/address/get",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.GetSingleAddressHandler),
		),
	)
	// update address
	mux.Handle("/address/update",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.UpdateAddressHandler),
		),
	)

	// delete address
	mux.Handle("/address/delete",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.DeleteAddressHandler),
		),
	)
}
