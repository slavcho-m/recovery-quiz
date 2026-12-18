package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/dynamo"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/memory"
)

// Where sessions are kept.
const (
	storeMemory   = "memory"
	storeDynamoDB = "dynamodb"
)

// settings is everything the process reads from its environment.
type settings struct {
	// lambda is true when the AWS Lambda runtime started the process.
	lambda bool
	// store is storeMemory or storeDynamoDB.
	store string
	// table and endpoint are for storeDynamoDB. endpoint is optional and
	// points the client at DynamoDB Local.
	table    string
	endpoint string
}

// loadSettings reads and checks the environment, so a missing or wrong value
// stops the process at start-up with a clear message instead of failing on
// the first request.
//
//	STORE             memory (local default) or dynamodb (Lambda default)
//	TABLE_NAME        the DynamoDB table; required with STORE=dynamodb
//	DYNAMODB_ENDPOINT optional, e.g. http://localhost:8000 for DynamoDB Local
func loadSettings(getenv func(string) string) (settings, error) {
	s := settings{
		lambda:   getenv("AWS_LAMBDA_RUNTIME_API") != "",
		store:    getenv("STORE"),
		table:    getenv("TABLE_NAME"),
		endpoint: getenv("DYNAMODB_ENDPOINT"),
	}
	if s.store == "" {
		s.store = storeMemory
		if s.lambda {
			s.store = storeDynamoDB
		}
	}
	switch s.store {
	case storeMemory:
		if s.lambda {
			return s, errors.New("STORE=memory cannot run on Lambda: sessions would vanish between invocations; use STORE=dynamodb")
		}
	case storeDynamoDB:
		if s.table == "" {
			return s, errors.New("STORE=dynamodb needs TABLE_NAME (the DynamoDB table name)")
		}
	default:
		return s, fmt.Errorf("STORE=%q is not supported: use %q or %q", s.store, storeMemory, storeDynamoDB)
	}
	return s, nil
}

// newRepository builds the session store the settings ask for. AWS
// credentials and region come from the standard chain (environment, shared
// config, or the Lambda execution role); nothing is configured in code.
func newRepository(ctx context.Context, s settings, clock session.Clock) (session.Repository, error) {
	if s.store == storeMemory {
		return memory.New(clock), nil
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if s.endpoint != "" {
			o.BaseEndpoint = aws.String(s.endpoint)
		}
	})
	return dynamo.New(client, s.table, clock), nil
}
