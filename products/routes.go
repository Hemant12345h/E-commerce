package products

import (
	"ecommerce-go/middleware"
	"net/http"
)

func RegisterProductRoutes(mux *http.ServeMux, handler *Handler) {

	mux.Handle("/products/add",
		middleware.AuthMiddleware(http.HandlerFunc(handler.AddProductHandler)),
	)

	mux.Handle("/products/update",
		middleware.AuthMiddleware(http.HandlerFunc(handler.UpdateProductHandler)),
	)

	mux.HandleFunc("/products/delete", handler.DeleteProductHandler)

	
	mux.Handle("/products",
		middleware.AuthMiddleware(http.HandlerFunc(handler.GetAllProductsHandler)),
	)
}