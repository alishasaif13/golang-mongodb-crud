package main

import (
	students "CRUD/student"
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// db connect
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Mongo Connect Error:", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Mongo Ping Error:", err)
	}
	fmt.Println("Connected to MongoDB!")

	collection := client.Database("golang_crud_db").Collection("students")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nChoose action: 1-Insert 2-Read 3-Update 4-Delete 5-Exit")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Enter Name: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			fmt.Print("Enter Age: ")
			ageStr, _ := reader.ReadString('\n')
			age, _ := strconv.Atoi(strings.TrimSpace(ageStr))

			fmt.Print("Enter Course: ")
			course, _ := reader.ReadString('\n')
			course = strings.TrimSpace(course)

			student := students.Student{Name: name, Age: age, Course: course}
			students.InsertStudent(collection, student)

		case "2":
			fmt.Print("Enter Name to fetch: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			s := students.GetStudent(collection, name)
			fmt.Println("Fetched student:", s)

		case "3":
			fmt.Print("Enter Name to update: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Enter new Age: ")
			ageStr, _ := reader.ReadString('\n')
			newAge, _ := strconv.Atoi(strings.TrimSpace(ageStr))
			students.UpdateStudentAge(collection, name, newAge)

		case "4":
			fmt.Print("Enter Name to delete: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			students.DeleteStudent(collection, name)

		case "5":
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}
