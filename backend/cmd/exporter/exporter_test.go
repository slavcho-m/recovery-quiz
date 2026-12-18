package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/fhir"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

const (
	sessionA = "AAAAAAAAAAAAAAAAAAAAAA"
	sessionB = "BBBBBBBBBBBBBBBBBBBBBB"
	sessionC = "CCCCCCCCCCCCCCCCCCCCCC"
)

type put struct {
	in   *s3.PutObjectInput
	body []byte
}

// fakeS3 records every put; failFor makes the put of one key fail.
type fakeS3 struct {
	puts    []put
	failKey string
}

func (f *fakeS3) PutObject(_ context.Context, in *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if *in.Key == f.failKey {
		return nil, errors.New("AccessDenied: simulated")
	}
	body, _ := io.ReadAll(in.Body)
	f.puts = append(f.puts, put{in: in, body: body})
	return &s3.PutObjectOutput{}, nil
}

func str(s string) events.DynamoDBAttributeValue { return events.NewStringAttribute(s) }

// answersFor answers every question the flow asks, with its first option (or
// the minimum), and returns them in the stored shape.
func answersFor(t *testing.T, q questionnaire.Questionnaire) events.DynamoDBAttributeValue {
	t.Helper()
	answers := map[string]questionnaire.Answer{}
	stored := map[string]events.DynamoDBAttributeValue{}
	for {
		id, done := questionnaire.Next(q, answers)
		if done {
			break
		}
		item, _ := q.Item(id)
		a := questionnaire.Answer{}
		if item.Type == questionnaire.TypeInteger {
			n := *item.MinValue
			a.Integer = &n
			stored[id] = events.NewMapAttribute(map[string]events.DynamoDBAttributeValue{"integer": events.NewNumberAttribute(strconv.Itoa(n))})
		} else {
			c := item.AnswerOptions[0].Code
			a.Code = &c
			stored[id] = events.NewMapAttribute(map[string]events.DynamoDBAttributeValue{"code": str(c)})
		}
		var err error
		if answers, err = questionnaire.Apply(q, answers, id, a); err != nil {
			t.Fatal(err)
		}
	}
	return events.NewMapAttribute(stored)
}

// image is a stream NewImage of a session item.
func image(t *testing.T, q questionnaire.Questionnaire, id, status string) map[string]events.DynamoDBAttributeValue {
	t.Helper()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	m := map[string]events.DynamoDBAttributeValue{
		"pk":                   str("SESSION#" + id),
		"questionnaireUrl":     str(q.URL),
		"questionnaireVersion": str(q.Version),
		"scoringVersion":       str("1.0.0"),
		"status":               str(status),
		"answers":              answersFor(t, q),
		"version":              events.NewNumberAttribute("3"),
		"createdAt":            str(at),
		"updatedAt":            str(at),
		"expiresAt":            str(at),
		"ttl":                  events.NewNumberAttribute("1800000000"),
	}
	if status == "completed" {
		m["completedAt"] = str(at)
	}
	return m
}

func record(seq string, newImage map[string]events.DynamoDBAttributeValue) events.DynamoDBEventRecord {
	return events.DynamoDBEventRecord{
		EventName: "MODIFY",
		Change:    events.DynamoDBStreamRecord{SequenceNumber: seq, NewImage: newImage},
	}
}

func setup(t *testing.T) (*Exporter, *fakeS3, *bytes.Buffer, questionnaire.Questionnaire) {
	t.Helper()
	q, _, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeS3{}
	logs := &bytes.Buffer{}
	return NewExporter(fake, "export-bucket", "key-arn", q, slog.New(slog.NewJSONHandler(logs, nil))), fake, logs, q
}

func keyFor(id string) string {
	sum := sha256.Sum256([]byte(id))
	h := hex.EncodeToString(sum[:])
	return "responses/" + h[:2] + "/" + h + ".json"
}

func TestCompletedRecordIsWrittenAsFHIR(t *testing.T) {
	ex, fake, _, q := setup(t)
	resp, err := ex.Handle(context.Background(), events.DynamoDBEvent{Records: []events.DynamoDBEventRecord{record("1", image(t, q, sessionA, "completed"))}})
	if err != nil || len(resp.BatchItemFailures) != 0 {
		t.Fatalf("err=%v failures=%v", err, resp.BatchItemFailures)
	}
	if len(fake.puts) != 1 {
		t.Fatalf("%d puts, want 1", len(fake.puts))
	}
	in := fake.puts[0].in
	if *in.Bucket != "export-bucket" || *in.Key != keyFor(sessionA) {
		t.Fatalf("bucket %q key %q", *in.Bucket, *in.Key)
	}
	if *in.ContentType != "application/fhir+json" || in.ServerSideEncryption != s3types.ServerSideEncryptionAwsKms || *in.SSEKMSKeyId != "key-arn" {
		t.Fatalf("content type / encryption wrong: %q %v %v", *in.ContentType, in.ServerSideEncryption, in.SSEKMSKeyId)
	}
	var got fhir.FHIRQuestionnaireResponse
	if err := json.Unmarshal(fake.puts[0].body, &got); err != nil {
		t.Fatal(err)
	}
	if got.ResourceType != "QuestionnaireResponse" || got.Status != "completed" || got.Questionnaire != q.URL+"|"+q.Version {
		t.Fatalf("unexpected resource: %+v", got)
	}
	if len(got.Item) == 0 {
		t.Fatal("no items exported")
	}
	// Items follow the questionnaire's order.
	pos := map[string]int{}
	for i, it := range q.Items {
		pos[it.LinkID] = i
	}
	for i := 1; i < len(got.Item); i++ {
		if pos[got.Item[i-1].LinkID] >= pos[got.Item[i].LinkID] {
			t.Fatalf("items out of order at %d: %s before %s", i, got.Item[i-1].LinkID, got.Item[i].LinkID)
		}
	}
}

func TestKeyHoldsNoSessionID(t *testing.T) {
	key, short := objectKey(sessionA)
	if strings.Contains(key, sessionA) || strings.Contains(key, "SESSION") {
		t.Fatalf("key leaks the session ID: %s", key)
	}
	if !regexp.MustCompile(`^responses/[0-9a-f]{2}/[0-9a-f]{64}\.json$`).MatchString(key) || key != keyFor(sessionA) || !strings.HasPrefix(key[len("responses/xx/"):], short) {
		t.Fatalf("unexpected key shape %s", key)
	}
	again, _ := objectKey(sessionA)
	if again != key {
		t.Fatal("same session must give the same key (idempotent retries)")
	}
}

func TestOtherItemsAreSkipped(t *testing.T) {
	ex, fake, _, q := setup(t)
	idemp := map[string]events.DynamoDBAttributeValue{"pk": str("IDEMP#key"), "status": str("completed")}
	resp, _ := ex.Handle(context.Background(), events.DynamoDBEvent{Records: []events.DynamoDBEventRecord{
		record("1", image(t, q, sessionA, "in_progress")),
		record("2", idemp),
		{EventName: "REMOVE", Change: events.DynamoDBStreamRecord{SequenceNumber: "3"}},
	}})
	if len(fake.puts) != 0 || len(resp.BatchItemFailures) != 0 {
		t.Fatalf("puts=%d failures=%v", len(fake.puts), resp.BatchItemFailures)
	}
}

func TestMalformedImageFailsOnlyThatRecord(t *testing.T) {
	ex, fake, _, q := setup(t)
	bad := image(t, q, sessionB, "completed")
	bad["createdAt"] = str("not a time")
	short := map[string]events.DynamoDBAttributeValue{"pk": str("SESSION#"), "status": str("completed")}
	resp, err := ex.Handle(context.Background(), events.DynamoDBEvent{Records: []events.DynamoDBEventRecord{
		record("1", image(t, q, sessionA, "completed")),
		record("2", bad),
		record("3", short),
		record("4", image(t, q, sessionC, "completed")),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 2 || resp.BatchItemFailures[0].ItemIdentifier != "2" || resp.BatchItemFailures[1].ItemIdentifier != "3" {
		t.Fatalf("failures %+v, want records 2 and 3", resp.BatchItemFailures)
	}
	if len(fake.puts) != 2 || *fake.puts[0].in.Key != keyFor(sessionA) || *fake.puts[1].in.Key != keyFor(sessionC) {
		t.Fatalf("the good records must still be written, got %d puts", len(fake.puts))
	}
}

func TestS3ErrorIsReported(t *testing.T) {
	ex, fake, logs, q := setup(t)
	fake.failKey = keyFor(sessionA)
	resp, _ := ex.Handle(context.Background(), events.DynamoDBEvent{Records: []events.DynamoDBEventRecord{
		record("1", image(t, q, sessionA, "completed")),
		record("2", image(t, q, sessionB, "completed")),
	}})
	if len(resp.BatchItemFailures) != 1 || resp.BatchItemFailures[0].ItemIdentifier != "1" || len(fake.puts) != 1 {
		t.Fatalf("failures %+v puts %d", resp.BatchItemFailures, len(fake.puts))
	}
	if !strings.Contains(logs.String(), "cannot write the export") {
		t.Fatalf("failure not logged: %s", logs.String())
	}
}

func TestLogsHoldNeitherIDsNorAnswers(t *testing.T) {
	ex, fake, logs, q := setup(t)
	bad := image(t, q, sessionC, "completed")
	bad["updatedAt"] = str("nope")
	fake.failKey = keyFor(sessionB)
	ex.Handle(context.Background(), events.DynamoDBEvent{Records: []events.DynamoDBEventRecord{
		record("1", image(t, q, sessionA, "completed")),
		record("2", image(t, q, sessionB, "completed")),
		record("3", bad),
	}})
	out := logs.String()
	for _, id := range []string{sessionA, sessionB, sessionC} {
		if strings.Contains(out, id) {
			t.Fatalf("log contains a full session ID: %s", out)
		}
	}
	for _, it := range q.Items[:1] {
		if strings.Contains(out, it.LinkID) || strings.Contains(out, it.AnswerOptions[0].Code) {
			t.Fatalf("log contains answer data: %s", out)
		}
	}
	if !strings.Contains(out, "session exported") {
		t.Fatalf("expected a success log: %s", out)
	}
}

func TestBuildNeedsItsSettings(t *testing.T) {
	_, err := build(context.Background(), func(string) string { return "" }, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err == nil {
		t.Fatal("expected an error without EXPORT_BUCKET and KMS_KEY_ID")
	}
}
