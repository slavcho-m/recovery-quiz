package dynamo

import (
	"fmt"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

// SessionFromImage turns a DynamoDB Streams image (the NewImage of a stream
// record) into a Session. A stream delivers attribute values in the Lambda
// events' own types, so they are converted to the SDK's types first and then
// decoded by the same code that reads items from the table: there is one
// field mapping, not two. An image that is not a session item is an error.
func SessionFromImage(image map[string]events.DynamoDBAttributeValue) (session.Session, error) {
	raw := make(map[string]types.AttributeValue, len(image))
	for name, value := range image {
		converted, err := fromStreamValue(value)
		if err != nil {
			return session.Session{}, fmt.Errorf("dynamo: image attribute %q: %w", name, err)
		}
		raw[name] = converted
	}
	return fromItem(raw)
}

// fromStreamValue converts one stream attribute value, recursively.
func fromStreamValue(v events.DynamoDBAttributeValue) (types.AttributeValue, error) {
	switch v.DataType() {
	case events.DataTypeString:
		return &types.AttributeValueMemberS{Value: v.String()}, nil
	case events.DataTypeNumber:
		return &types.AttributeValueMemberN{Value: v.Number()}, nil
	case events.DataTypeBoolean:
		return &types.AttributeValueMemberBOOL{Value: v.Boolean()}, nil
	case events.DataTypeNull:
		return &types.AttributeValueMemberNULL{Value: true}, nil
	case events.DataTypeBinary:
		return &types.AttributeValueMemberB{Value: v.Binary()}, nil
	case events.DataTypeBinarySet:
		return &types.AttributeValueMemberBS{Value: v.BinarySet()}, nil
	case events.DataTypeStringSet:
		return &types.AttributeValueMemberSS{Value: v.StringSet()}, nil
	case events.DataTypeNumberSet:
		return &types.AttributeValueMemberNS{Value: v.NumberSet()}, nil
	case events.DataTypeMap:
		m := make(map[string]types.AttributeValue, len(v.Map()))
		for k, inner := range v.Map() {
			c, err := fromStreamValue(inner)
			if err != nil {
				return nil, err
			}
			m[k] = c
		}
		return &types.AttributeValueMemberM{Value: m}, nil
	case events.DataTypeList:
		l := make([]types.AttributeValue, 0, len(v.List()))
		for _, inner := range v.List() {
			c, err := fromStreamValue(inner)
			if err != nil {
				return nil, err
			}
			l = append(l, c)
		}
		return &types.AttributeValueMemberL{Value: l}, nil
	default:
		return nil, fmt.Errorf("unsupported attribute type %v", v.DataType())
	}
}

// checkSessionKey reports whether pk is a session item's key.
func checkSessionKey(pk string) error {
	if !strings.HasPrefix(pk, sessionPrefix) || len(pk) == len(sessionPrefix) {
		return fmt.Errorf("dynamo: item is not a session (pk has no %s prefix)", sessionPrefix)
	}
	return nil
}
