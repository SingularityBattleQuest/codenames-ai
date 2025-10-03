package config

import "testing"

func TestLoadSuccess(t *testing.T) {
	const table = "test-table"
	t.Setenv("DYNAMODB_TABLE", table)
	t.Setenv("LOCAL_HTTP", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.DynamoDBTable != table {
		t.Fatalf("expected table %q, got %q", table, cfg.DynamoDBTable)
	}

	if !cfg.LocalHTTP {
		t.Fatalf("expected LocalHTTP to be true")
	}
}

func TestLoadMissingTable(t *testing.T) {
	t.Setenv("DYNAMODB_TABLE", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when DYNAMODB_TABLE is missing")
	}
}

func TestLoadLocalHttpFalse(t *testing.T) {
	const table = "test-table"
	t.Setenv("DYNAMODB_TABLE", table)
	t.Setenv("LOCAL_HTTP", "0")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.LocalHTTP {
		t.Fatalf("expected LocalHTTP to be false")
	}
}
