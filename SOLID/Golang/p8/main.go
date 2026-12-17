package main

import (
	"fmt"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Phase 1 — Core Go Basics

// These make sure your Go syntax and fundamentals are solid.

// 1. Struct and Methods

// Requirement:
// Create a User struct with ID, Name, and Email. Create methods to print user details and update the user's email.

// Concepts: structs, methods, pointer receivers.

type User struct {
	ID    primitive.ObjectID
	Name  string
	Email string
}

func (user *User) printUserDetails() {
	fmt.Println("user details are", user.ID, user.Name, user.Email)
}

func main() {
	user := User{
		ID:    primitive.NewObjectID(),
		Name:  "sindhucd",
		Email: "sinhushree.d@melento.ai",
	}
	user.printUserDetails()
	user.Email = "sindhucd@melento.ai"
	user.printUserDetails()
}
