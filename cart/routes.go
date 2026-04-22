package cart

import (
	"ecommerce-go/middleware"
	"net/http"
)

func RegisterCartRoutes(mux *http.ServeMux, handler *Handler) {

	mux.Handle("/cart/add",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.AddToCartHandler),
		),
	)

	mux.Handle("/cart/update",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.UpdateCartHandler),
		),
	)

	mux.Handle("/cart/delete",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.DeleteCartHandler),
		),
	)

	mux.Handle("/cart/all",
		middleware.AuthMiddleware(
			http.HandlerFunc(handler.GetCartHandler),
		),
	)
}