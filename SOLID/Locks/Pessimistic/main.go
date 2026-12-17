package pessimistic

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Account struct {
	ID      string  `json:"_id" bson:"_id"`
	Balance float64 `json:"balance" bson:"balance"`
	Locked  bool    `json:"locked" bson:"locked"`
}

//Pessimistic and Optimistic locking
// Database level — both are strategies for managing concurrent access to shared data in a database.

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
			Key:   "locked",
			Value: false,
		},
		{
			Key:   "_id",
			Value: ID,
		},
	}
	LockUpdate := bson.D{
		{
			Key: "$set",
			Value: bson.D{
				{
					Key:   "locked",
					Value: true,
				},
			},
		},
	}
	result, err := collection.UpdateOne(context.TODO(), LockFilter, LockUpdate)
	if err != nil {
		log.Error(err)
		return
	}
	if result.ModifiedCount == 0 {
		log.Info("account is already locked")
		return
	}

	//find the doc and update balance
	account := Account{}
	findFilter := bson.D{
		{
			Key:   "locked",
			Value: true,
		},
		{
			Key:   "_id",
			Value: ID,
		},
	}
	err = collection.FindOne(context.TODO(), findFilter).Decode(&account)
	if err != nil {
		log.Error(err)
		return
	}
	balance := account.Balance
	balance = balance - 100

	updateFilter := bson.D{
		{
			Key: "$set",
			Value: bson.D{
				{
					Key:   "balance",
					Value: balance,
				},
			},
		},
	}
	_, err = collection.UpdateOne(context.TODO(), findFilter, updateFilter)
	if err != nil {
		log.Error(err)
		return
	}
	//release lock
	releaseFilter := bson.D{
		{
			Key:   "locked",
			Value: true,
		},
		{
			Key:   "_id",
			Value: ID,
		},
	}
	update := bson.D{
		{
			Key: "$set",
			Value: bson.D{
				{
					Key:   "locked",
					Value: false,
				},
			},
		},
	}
	defer func() {
		_, err = collection.UpdateOne(context.TODO(), releaseFilter, update)
		if err != nil {
			log.Error(err)
			return
		}
	}()
	endTime := time.Since(startTime)
	log.Infof("Execution time: %s", endTime)
}
