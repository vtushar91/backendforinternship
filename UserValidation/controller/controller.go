package controller

import (
	"encoding/json"
	"fmt"
	"myproject/Documents/tushar/UserValidation/helper"
	"myproject/Documents/tushar/UserValidation/model"
	"myproject/Documents/tushar/UserValidation/validation"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Methods", "POST")
	var user model.User
	_ = json.NewDecoder(r.Body).Decode(&user)
	err := helper.CreateUser(user)
	if err != nil {
		json.NewEncoder(w).Encode(err.Error())
	} else {
		json.NewEncoder(w).Encode("User created successfully")
	}
}
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Methods", "PUT")
	var user model.User
	params := mux.Vars(r)
	_ = json.NewDecoder(r.Body).Decode(&user)
	validate := validator.New()
	validate.RegisterValidation("name", validation.CheckName)
	validate.RegisterValidation("phoneno", validation.CheckPhoneNo)
	validate.RegisterValidation("pincode", validation.CheckPincode)
	validate.RegisterValidation("address", validation.CheckAddress)
	err1 := validate.Struct(user)
	if err1 != nil {
		json.NewEncoder(w).Encode("Validation fails!")
		return
	}
	count, err2 := validation.CheckDuplicate(user)
	if err2 != nil {
		return
	}
	if count != 0 {
		json.NewEncoder(w).Encode("Phone no already exists fails!")
		fmt.Println("hu")
		return
	}
	fmt.Println("oo")
	err := helper.UpdateUser(params["email"], user)
	if err != nil {
		json.NewEncoder(w).Encode(err)
		return
	}
	json.NewEncoder(w).Encode("user updated")
}
func DeleteOneUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Methods", "DELETE")
	params := mux.Vars(r)
	err := helper.DeleteOneUser(params["email"])
	if err != nil {
		json.NewEncoder(w).Encode("No User Found")
	} else {
		json.NewEncoder(w).Encode("User Deleted Succesfully")
	}
}
func GetAllUser(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()
	if !ok || username != "admin" || password != "secret123" {
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Methods", "GET")

	query := r.URL.Query()
	qpage := query.Get("page")
	qlimit := query.Get("limit")

	page := 1
	limit := 10
	var err error

	if qpage != "" {
		page, err = strconv.Atoi(qpage)
		if err != nil || page < 1 {
			http.Error(w, `{"error": "Invalid page number"}`, http.StatusBadRequest)
			return
		}
	}

	if qlimit != "" {
		limit, err = strconv.Atoi(qlimit)
		if err != nil || limit < 1 {
			http.Error(w, `{"error": "Invalid limit number"}`, http.StatusBadRequest)
			return
		}
	}

	skip := (page - 1) * limit
	alluser := helper.GetAllUser(skip, limit)

	if err := json.NewEncoder(w).Encode(alluser); err != nil {
		http.Error(w, "Failed to encode users", http.StatusInternalServerError)
	}
}
