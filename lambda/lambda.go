package main

import (
	"context"

	"github.com/autopilot3/ap3-reference-api-go/server"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

func main() {
	srv := server.FromEnv(context.Background())
	adapter := httpadapter.New(srv)
	lambda.Start(adapter.Proxy)
}
