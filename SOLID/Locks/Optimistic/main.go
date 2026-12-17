package main

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

//Optimistic locking can be demonstrated through a version field in the document

type Account struct {
	ID      string  `json:"_id" bson:"_id"`
	Balance float64 `json:"balance" bson:"balance"`
	Version int     `json:"version" bson:"version"`
}

func main() {
	client, err := mongo.Connect(
		context.TODO(),
		options.Client().ApplyURI("mongodb://localhost:27017"),
	)
	startTime := time.Now()
	if err != nil {
		panic(err)
	}
	collection := client.Database("bank").Collection("accounts")

	//acquire lock
	ID, err := primitive.ObjectIDFromHex("6a044fd269676d7014a7daba")
	if err != nil {
		log.Error(err)
		return
	}
	LockFilter := bson.D{
		{
			Key:   "_id",
			Value: ID,
		},
	}
	account := Account{}
	err = collection.FindOne(context.TODO(), LockFilter).Decode(&account)
	if err != nil {
		log.Error(err)
		return
	}
	oldversion := account.Version
	oldBalance := account.Balance
	newBalance := oldBalance - 100
	filter := bson.D{
		{
			Key:   "version",
			Value: oldversion,
		},
		{
			Key:   "_id",
			Value: ID,
		},
	}
	update := bson.M{
		"$set": bson.M{
			"balance": newBalance,
		},
		"$inc": bson.M{
			"version": 1,
		},
	}
	result, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		log.Error(err)
		return
	}
	if result.ModifiedCount == 0 {
		log.Info("account was modified by another transaction, please retry")
		return
	}
	endTime := time.Since(startTime)
	log.Infof("Execution time: %s", endTime)
}
