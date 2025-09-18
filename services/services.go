package services

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"

	mongohelpers "github.com/autopilot3/ap3-helpers-go/mongo"
	"github.com/autopilot3/ap3-helpers-go/pricehelpers"

	acclient "github.com/autopilot3/ap3-accounts-api-go/client"
	"github.com/autopilot3/ap3-reference-api-go/config"

	// Update service
	auth "github.com/autopilot3/ap3-auth-go"
	httpauth "github.com/autopilot3/ap3-helpers-go/http/auth"
	"github.com/autopilot3/ap3-reference-api-go/services/something"
)

type Services struct {
	Auth         auth.Service
	InternalAuth *httpauth.STSServer
	// Update your service
	Something *something.Service

	MongoClient *mongo.Client
	MongoDB     *mongo.Database
}

func New(ctx context.Context, conf *config.Config) *Services {
	accountsClient, err := acclient.NewFromEnv(ctx, "ap3-reference-api")
	if err != nil {
		panic(fmt.Errorf("Failed to init accounts client %w", err))
	}

	authService, err := auth.CreateAPIAuth(conf.JwtSecret, auth.SplitSecrets(conf.JwtAltSecrets), accountsClient.CheckUserAccessToInstance)
	if err != nil {
		panic(fmt.Errorf("Failed to create auth service: %w", err))
	}

	mongoCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	mongoClient, err := mongohelpers.CreateMongoClient(mongoCtx, conf.SomeServiceMongoURL)
	if err != nil {
		panic(fmt.Errorf("Couldn't connect to Mongo: %w", err))
	}
	mongoDB := mongoClient.Database(conf.SomeServiceMongoDB)
	// Initialise service
	somethingService := something.Create(conf)

	if err := pricehelpers.InitTodayCurrencyFromEnv(); err != nil {
		panic(err)
	}

	services := &Services{
		Auth:         authService,
		InternalAuth: httpauth.NewSTSServer(conf.AwsAccount),
		// Add initialised service
		Something:   somethingService,
		MongoClient: mongoClient,
		MongoDB:     mongoDB,
	}
	return services
}
