package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/slavcho-m/recovery-quiz/backend/content"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler, err := build(context.Background(), os.Getenv, logger)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exporter:", err)
		os.Exit(1)
	}
	lambda.Start(handler.Handle)
}

// build wires the exporter from its environment. Missing settings stop the
// function at start-up, not on the first record.
func build(ctx context.Context, getenv func(string) string, logger *slog.Logger) (*Exporter, error) {
	bucket, keyID := getenv("EXPORT_BUCKET"), getenv("KMS_KEY_ID")
	if bucket == "" || keyID == "" {
		return nil, errors.New("EXPORT_BUCKET and KMS_KEY_ID are required")
	}
	q, _, err := content.Load()
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	return NewExporter(s3.NewFromConfig(cfg), bucket, keyID, q, logger), nil
}
