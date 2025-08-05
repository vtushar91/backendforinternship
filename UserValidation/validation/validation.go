package validation

import (
	"context"
	"myproject/Documents/tushar/UserValidation/db"
	"myproject/Documents/tushar/UserValidation/model"
	"regexp"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson"
)

func CheckName(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	re := regexp.MustCompile(`^[a-zA-Z]+$`)
	if len(name) <= 20 && re.MatchString(name) {
		return true
	}
	return false
}
func CheckPincode(fl validator.FieldLevel) bool {
	pincode := fl.Field().String()
	re3 := regexp.MustCompile(`^\d{6}$`)
	re4 := regexp.MustCompile(`^(0{10}|1{10}|2{10}|3{10}|4{10}|5{10}|6{10}|7{10}|8{10}|9{10})$`)
	re5 := regexp.MustCompile(`^0`)
	if re3.MatchString(pincode) {
		if re4.MatchString(pincode) || re5.MatchString(pincode) {
			return false
		}
	} else {
		return false
	}
	return true
}
func CheckPhoneNo(fl validator.FieldLevel) bool {
	phoneno := fl.Field().String()
	re1 := regexp.MustCompile(`^\d{10}$`)
	re2 := regexp.MustCompile(`^(0{10}|1{10}|2{10}|3{10}|4{10}|5{10}|6{10})$`)
	re5 := regexp.MustCompile(`^0`)
	if re1.MatchString(phoneno) {
		if re2.MatchString(phoneno) || re5.MatchString(phoneno) {
			return false
		}
	} else {
		return false
	}
	return true
}
func CheckEmail(fl validator.FieldLevel) bool {
	email := fl.Field().String()
	return (strings.Contains(email, "@") && strings.Contains(email, ".com"))
}
func CheckAddress(fl validator.FieldLevel) bool {
	address := fl.Field().String()
	for _, ch := range address {
		if ch == ' ' || ch == '-' || ch == '/' || unicode.IsDigit(ch) || unicode.IsLetter(ch) {
			continue
		} else {
			return false
		}
	}
	return true
}

func CheckNameX(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	matched, _ := regexp.MatchString(`^[A-Za-z\s]+$`, name)
	return matched
}

func CheckDuplicate(a model.User) (int64, error) {
	filter := bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "email", Value: a.Email}},
		bson.D{{Key: "phoneno", Value: a.PhoneNo}},
	}}}

	count, err := db.Collection.CountDocuments(context.TODO(), filter)
	if err != nil {
		return 0, err
	}
	return count, nil
}
