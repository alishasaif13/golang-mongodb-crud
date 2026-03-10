package students

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Student struct {
	Name   string `bson:"name"`
	Age    int    `bson:"age"`
	Course string `bson:"course"`
}

// inert data
func InsertStudent(collection *mongo.Collection, student Student) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := collection.InsertOne(ctx, student)
	if err != nil {
		log.Fatal("InsertStudent error:", err)
	}
	fmt.Println("Inserted student with ID:", result.InsertedID)
}

// get
func GetStudent(collection *mongo.Collection, name string) Student {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var student Student
	filter := bson.M{"name": name}
	err := collection.FindOne(ctx, filter).Decode(&student)
	if err != nil {
		log.Fatal("GetStudent error:", err)
	}
	return student
}

// updateS
func UpdateStudentAge(collection *mongo.Collection, name string, newAge int) {
	ctx := context.Background()
	filter := bson.M{"name": name}
	update := bson.M{"$set": bson.M{"age": newAge}}
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		log.Fatal("UpdateStudentAge error:", err)
	}
	fmt.Printf("Matched %v document(s), Modified %v document(s)\n", result.MatchedCount, result.ModifiedCount)
}

// delete
func DeleteStudent(collection *mongo.Collection, name string) {
	ctx := context.Background()
	filter := bson.M{"name": name}
	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		log.Fatal("DeleteStudent error:", err)
	}
	fmt.Printf("Deleted %v document(s)\n", result.DeletedCount)
}
