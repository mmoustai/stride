package main

import (
	"context"
	"fmt"
	"os"

	mongohelpers "github.com/autopilot3/ap3-helpers-go/mongo"
	"github.com/autopilot3/ap3-reference-api-go/config"
	"github.com/autopilot3/ap3-reference-api-go/services/something"
	mgo "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// this script must be run manually for each environment
// it will ensure that all collections have necessary indexes
// LEGIT environment variable should be set to 1 to actually create indexes

var legit = os.Getenv("LEGIT") != ""

func main() {
	conf := config.FromEnv()
	ctx := context.Background()

	if conf.LogJSON {
		legit = true
	}
	updateMongo(ctx, conf)
}

func updateMongo(ctx context.Context, conf *config.Config) {
	client, err := mgo.Connect(ctx, options.Client().ApplyURI(conf.SomeServiceMongoURL))
	if err != nil {
		panic(fmt.Errorf("Couldn't connect to Mongo: %s", err.Error()))
	}

	subscriptionsCol := client.Database(conf.SomeServiceMongoDB).Collection(something.SomeCollection)
	subscriptionsColIndexes := []*mongohelpers.Index{
		mongohelpers.NewIndex("some_field").SetUnique(true),
		mongohelpers.NewIndex("another_field"),
	}
	if err := mongohelpers.EnsureIndexes(ctx, legit, subscriptionsCol, subscriptionsColIndexes...); err != nil {
		panic(err)
	}
}
