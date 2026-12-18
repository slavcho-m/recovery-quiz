package questionnaire

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Parse decodes a questionnaire from JSON.
//
// Unknown fields are rejected: a misspelt key such as "enableWen" would
// otherwise be silently ignored and quietly change how the quiz behaves.
// Parse only checks the JSON shape; call Validate for the semantic rules.
func Parse(data []byte) (Questionnaire, error) {
	var q Questionnaire
	if err := DecodeStrict(data, &q); err != nil {
		return Questionnaire{}, fmt.Errorf("parse questionnaire: %w", err)
	}
	return q, nil
}

// DecodeStrict decodes exactly one JSON value into v, rejecting unknown
// fields and any trailing content. The scoring package uses it too, so both
// documents are parsed with the same strictness.
func DecodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after the JSON document")
	}
	return nil
}
