package main

import (
	"fmt"
	"log"
	"myproject/Documents/tushar/UserValidation/router"
	"net/http"
)

func main() {
	r := router.Router()
	fmt.Println("UserValidation Api")
	fmt.Println("Server is getting started ...")
	log.Fatal(http.ListenAndServe(":8080", r))
	fmt.Println("listening at port 8080...")
}
