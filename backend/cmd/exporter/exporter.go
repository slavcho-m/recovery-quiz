// Command exporter is the FHIR exporter Lambda. When a quiz session completes,
// the DynamoDB stream delivers the finished item here and the exporter writes
// its FHIR R4 QuestionnaireResponse to an encrypted S3 bucket: the "intake ->
// record (EMR)" hand-off of the product, as a file drop.
//
//	EXPORT_BUCKET  the bucket to write to (required)
//	KMS_KEY_ID     the customer-managed key the objects are encrypted with (required)
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/slavcho-m/recovery-quiz/backend/internal/fhir"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/dynamo"
)

const (
	sessionPrefix = "SESSION#"
	contentType   = "application/fhir+json"
)

// S3Putter is the part of the S3 client the exporter uses. *s3.Client
// satisfies it; tests pass a fake.
type S3Putter interface {
	PutObject(ctx context.Context, in *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

// Exporter writes completed sessions to S3.
type Exporter struct {
	s3            S3Putter
	bucket        string
	kmsKeyID      string
	questionnaire questionnaire.Questionnaire
	logger        *slog.Logger
}

// NewExporter returns an Exporter that writes to bucket, encrypted with kmsKeyID.
func NewExporter(client S3Putter, bucket, kmsKeyID string, q questionnaire.Questionnaire, logger *slog.Logger) *Exporter {
	return &Exporter{s3: client, bucket: bucket, kmsKeyID: kmsKeyID, questionnaire: q, logger: logger}
}

// objectKey is "responses/<first 2 hex of hash>/<sha256(sessionID) hex>.json".
//
// The key holds a hash, never the session ID: object keys show up in bucket
// listings, access logs and CloudTrail, and the session ID is a credential
// (whoever has it can read the session). The two-character folder spreads the
// objects over 256 prefixes.
//
// The key depends only on the session, so a retried or replayed record writes
// the same object again instead of creating a second one: the export is
// idempotent.
func objectKey(sessionID string) (key, shortHash string) {
	sum := sha256.Sum256([]byte(sessionID))
	full := hex.EncodeToString(sum[:])
	return "responses/" + full[:2] + "/" + full + ".json", full[:8]
}

// Handle exports every completed session in the batch. It reports the records
// that failed (partial batch response) so Lambda retries only those: one bad
// record never re-sends the good ones. It never returns an error itself, as
// that would make Lambda retry the whole batch.
func (e *Exporter) Handle(ctx context.Context, event events.DynamoDBEvent) (events.DynamoDBEventResponse, error) {
	failures := []events.DynamoDBBatchItemFailure{}
	for _, record := range event.Records {
		if err := e.exportRecord(ctx, record); err != nil {
			failures = append(failures, events.DynamoDBBatchItemFailure{ItemIdentifier: record.Change.SequenceNumber})
		}
	}
	return events.DynamoDBEventResponse{BatchItemFailures: failures}, nil
}

func (e *Exporter) exportRecord(ctx context.Context, record events.DynamoDBEventRecord) error {
	image := record.Change.NewImage

	// Defence in depth: the event source mapping already filters on exactly
	// this (a completed SESSION# item), but a wrong filter must not turn into
	// exports of in-progress sessions or idempotency keys.
	if !isCompletedSession(image) {
		e.logger.InfoContext(ctx, "record skipped", "reason", "not a completed session")
		return nil
	}

	s, err := dynamo.SessionFromImage(image)
	if err != nil {
		// Never log the image: it holds the answers.
		e.logger.ErrorContext(ctx, "cannot decode the session image", "error", err)
		return err
	}
	if s.Status != session.StatusCompleted {
		e.logger.InfoContext(ctx, "record skipped", "reason", "not a completed session")
		return nil
	}

	body, err := json.Marshal(fhir.QuestionnaireResponse(e.questionnaire, s))
	if err != nil {
		e.logger.ErrorContext(ctx, "cannot encode the FHIR response", "error", err)
		return err
	}
	key, shortHash := objectKey(s.ID)
	_, err = e.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket:               aws.String(e.bucket),
		Key:                  aws.String(key),
		Body:                 bytes.NewReader(body),
		ContentType:          aws.String(contentType),
		ServerSideEncryption: s3types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId:          aws.String(e.kmsKeyID),
	})
	if err != nil {
		e.logger.ErrorContext(ctx, "cannot write the export", "session", shortHash, "error", err)
		return fmt.Errorf("put %s: %w", key, err)
	}
	e.logger.InfoContext(ctx, "session exported", "session", shortHash)
	return nil
}

// isCompletedSession is the same test as the event source filter.
func isCompletedSession(image map[string]events.DynamoDBAttributeValue) bool {
	pk, ok := image["pk"]
	if !ok || pk.DataType() != events.DataTypeString || !strings.HasPrefix(pk.String(), sessionPrefix) {
		return false
	}
	status, ok := image["status"]
	return ok && status.DataType() == events.DataTypeString && status.String() == session.StatusCompleted
}
