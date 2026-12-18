package main

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadSettings(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		store   string
		lambda  bool
		wantErr string
	}{
		{"local default is memory", nil, "memory", false, ""},
		{"lambda default is dynamodb", map[string]string{"AWS_LAMBDA_RUNTIME_API": "x", "TABLE_NAME": "t"}, "dynamodb", true, ""},
		{"lambda without a table", map[string]string{"AWS_LAMBDA_RUNTIME_API": "x"}, "", true, "TABLE_NAME"},
		{"dynamodb locally", map[string]string{"STORE": "dynamodb", "TABLE_NAME": "t", "DYNAMODB_ENDPOINT": "http://localhost:8000"}, "dynamodb", false, ""},
		{"dynamodb without a table", map[string]string{"STORE": "dynamodb"}, "", false, "TABLE_NAME"},
		{"memory on lambda", map[string]string{"AWS_LAMBDA_RUNTIME_API": "x", "STORE": "memory"}, "", true, "cannot run on Lambda"},
		{"unknown store", map[string]string{"STORE": "redis"}, "", false, "not supported"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := loadSettings(env(c.env))
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("want an error mentioning %q, got %v", c.wantErr, err)
				}
				return
			}
			if err != nil || got.store != c.store || got.lambda != c.lambda {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestRunFailsFastOnBadConfig(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run(t.Context(), env(map[string]string{"STORE": "dynamodb"}), &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "TABLE_NAME") {
		t.Fatalf("code %d, stderr %q", code, stderr.String())
	}
}
