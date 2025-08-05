package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
	ID       primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	FullName FullName           `json:"fullname"`
	Email    string             `json:"email" validate:"omitempty,email" `
	PhoneNo  string             `json:"phoneno" validate:"omitempty,phoneno"`
	Pincode  string             `json:"pincode" validate:"omitempty,pincode"`
	Address  string             `json:"address" validate:"omitempty,address"`
}
type FullName struct {
	FirstName string `json:"firstname" validate:"omitempty,name"`
	LastName  string `json:"lastname" validate:"omitempty,name"`
}
