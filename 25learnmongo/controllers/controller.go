package controllers

import (
	"context"
	"fmt"
	"log"
	"mongolearn/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var connectionString = "mongodb+srv://sample:sample@cluster0.ersksp3.mongodb.net/?appName=Cluster0"
var dbName string = "Netflix"
var colName string = "Watchlist"

var collection *mongo.Collection

func init() {
	// client option
	clientOption := options.Client().ApplyURI(connectionString)

	// connect to mongodb
	client, err := mongo.Connect(context.TODO(), clientOption)

	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Mongodb connection successful")

	collection = client.Database(dbName).Collection(colName)

	fmt.Println("collection instance is ready")
}

func insertOneMovie(movie models.Netflix) {
	result, err := collection.InsertOne(context.TODO(), movie)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result)
}

func updateOneMovie(movieId string) {
	id, _ := primitive.ObjectIDFromHex(movieId)

	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"watched": true}}

	// collection.UpdateByID(context.TODO(), id, update)
	result, err := collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result)
}

func deleteOneMovie(movieId string) {
	id, _ := primitive.ObjectIDFromHex(movieId)

	filter := bson.M{"_id": id}
	result, err := collection.DeleteOne(context.TODO(), filter)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("delete result", result)
}

func deleteAllMovies() {

	result, err := collection.DeleteMany(context.TODO(), bson.M{})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Delete all result", result)
}

func getAllMovies() []bson.M {
	cursor, err := collection.Find(context.TODO(), bson.M{})

	if err != nil {
		log.Fatal(err)
	}
	defer cursor.Close(context.TODO())

	var movies []bson.M

	for cursor.Next(context.TODO()) {
		var movie bson.M

		err := cursor.Decode(&movie)

		if err != nil {
			log.Fatal(err)
		}

		movies = append(movies, movie)
	}

	return movies
}
