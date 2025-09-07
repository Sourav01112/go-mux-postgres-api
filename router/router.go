package router

import (
	"go-mux-postgres-api/middleware"

	"github.com/gorilla/mux"
)

func Router() *mux.Router {

	router := mux.NewRouter()
	router.HandleFunc("/api/product/{id}", middleware.Getproduct).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/product", middleware.GetAllproduct).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/newproduct", middleware.Createproduct).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/product/{id}", middleware.Updateproduct).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/deleteproduct/{id}", middleware.Deleteproduct).Methods("DELETE", "OPTIONS")

	return router
}
