package helper

import (
	"context"
	"errors"
	"fmt"
	"log"
	"myproject/Documents/tushar/UserValidation/db"
	"myproject/Documents/tushar/UserValidation/model"
	"myproject/Documents/tushar/UserValidation/validation"

	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateUser(user model.User) error {
	validate := validator.New()
	validate.RegisterValidation("name", validation.CheckName)
	validate.RegisterValidation("email", validation.CheckEmail)
	validate.RegisterValidation("phoneno", validation.CheckPhoneNo)
	validate.RegisterValidation("pincode", validation.CheckPincode)
	validate.RegisterValidation("address", validation.CheckAddress)
	err := validate.Struct(user)
	if err != nil {
		return err
	}
	count, err := validation.CheckDuplicate(user)
	if err != nil {
		return err
	}
	if count != 0 {
		return errors.New("user Already exist")
	}
	inserted, err := db.Collection.InsertOne(context.Background(), user)
	if err != nil {
		return err
	}
	fmt.Println("User created succesfully with id: ", inserted.InsertedID)
	return nil

}
func UpdateUser(email string, user model.User) error {
	filter := bson.M{"email": email}
	updateFields := bson.D{}

	if user.FullName.FirstName != "" || user.FullName.LastName != "" {
		updateFields = append(updateFields, bson.E{Key: "fullname", Value: user.FullName})
	}
	if user.PhoneNo != "" {
		updateFields = append(updateFields, bson.E{Key: "phoneno", Value: user.PhoneNo})
	}
	if user.Pincode != "" {
		updateFields = append(updateFields, bson.E{Key: "pincode", Value: user.Pincode})
	}
	if user.Address != "" {
		updateFields = append(updateFields, bson.E{Key: "address", Value: user.Address})
	}

	if len(updateFields) == 0 {
		return fmt.Errorf("no valid fields provided for update")
	}

	update := bson.D{{Key: "$set", Value: updateFields}}

	opts := options.Update().SetUpsert(false)

	updated, err := db.Collection.UpdateOne(context.Background(), filter, update, opts)
	if err != nil {
		return err
	}
	if updated.MatchedCount > 0 {
		fmt.Println("User updated successfully")
	} else {
		fmt.Println("User not found!!")
	}
	return nil
}

func DeleteOneUser(email string) error {
	filter := bson.D{{Key: "email", Value: email}}
	deleted, err := db.Collection.DeleteOne(context.Background(), filter)
	if err != nil {
		return err
	}
	if deleted.DeletedCount > 0 {
		fmt.Println("User deleted successfully")
		return nil
	} else {
		return errors.New("no user found")
	}
}
func GetAllUser(skip int, limit int) []primitive.M {
	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))
	cur, err := db.Collection.Find(context.Background(), bson.D{{}}, opts)
	if err != nil {
		log.Fatal(err)
	}
	defer cur.Close(context.Background())
	var users []primitive.M
	for cur.Next(context.Background()) {
		var user bson.M
		err := cur.Decode(&user)
		if err != nil {
			log.Fatal(err)
		}
		users = append(users, user)
	}
	return users
}
