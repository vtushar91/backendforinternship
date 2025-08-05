package db

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const connectionString = "mongodb://localhost:27017/"
const dbName = "UserCreation"
const colName = "User"

var Collection *mongo.Collection

// var Client *mongo.Client

func init() {
	//creating options for connections

	clientOption := options.Client().ApplyURI(connectionString)

	//making connections to the options

	client, err := mongo.Connect(context.Background(), clientOption)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("connection is succesfull")
	Collection = client.Database(dbName).Collection(colName)
	fmt.Println("db & col are created")
}
