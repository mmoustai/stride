package config

import (
	"fmt"
	"os"

	"github.com/caarlos0/env"

	"github.com/autopilot3/ap3-config-go/aws"
	"github.com/autopilot3/ap3-config-go/version"
	"github.com/autopilot3/ap3-helpers-go/alpha"
	"github.com/autopilot3/ap3-helpers-go/interceptor"
	"github.com/autopilot3/ap3-helpers-go/logger"
)

type Config struct {
	// session
	JwtSecret     string `env:"AP3_JWT_SECRET,required"`
	JwtAltSecrets string `env:"AP3_JWT_ALT_SECRETS"`

	AwsAccount string `env:"AP3_AWS_ACCOUNT,required"`

	// Server 2 server communication token
	AdminSecret string `env:"AP3_ADMIN_SECRET,required"`

	SomeServiceMongoURL string `env:"AP3_SOME_SERVICE_MONGO_URL,required"`
	SomeServiceMongoDB  string `env:"AP3_SOME_SERVICE_MONGO_DB,required"`

	DebugID string `env:"DEBUG_ID"`

	// LogJson
	LogJSON bool `env:"LOG_JSON"`
}

func FromEnv() *Config {
	configPath := os.Getenv("AP3_LAMBDA_CONFIGURATION_URL")
	if configPath != "" {
		if err := aws.LoadYMLFromS3ToEnv(configPath); err != nil {
			panic(fmt.Errorf("Failed to load reference api configuration: %s", err))
		}
	}

	conf := &Config{}
	if err := env.Parse(conf); err != nil {
		panic(fmt.Errorf("Failed to get configuration from ENV: %s", err.Error()))
	}

	// Lambda logs into JSON
	if configPath != "" {
		conf.LogJSON = true
	} else {
		err := os.Setenv("AWS_SDK_LOAD_CONFIG", "true")
		if err != nil {
			panic(fmt.Errorf("Failed to set environment variable 'AWS_SDK_LOAD_CONFIG' to value 'true': %w", err))
		}
	}

	err := logger.InitAp3Logger(conf.LogJSON, "ap3-reference-api", "autopilot3", version.Version)
	if err != nil {
		panic(err)
	}

	alpha.InitFromEnv()

	logger.SetContextSugarFields(interceptor.GlobalTraceTags)
	return conf
}
