package router

import (
	"myproject/Documents/tushar/UserValidation/controller"

	"net/http"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func Router() http.Handler {
	router := mux.NewRouter()

	router.HandleFunc("/user", controller.CreateUser).Methods("POST")
	router.HandleFunc("/user/{email}", controller.UpdateUser).Methods("PUT")
	router.HandleFunc("/user/{email}", controller.DeleteOneUser).Methods("DELETE")
	router.HandleFunc("/user", controller.GetAllUser).Methods("GET")

	CorsHandler := handlers.CORS(
		handlers.AllowedOrigins([]string{"http://localhost:5173"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
	)

	return CorsHandler(router)
}
