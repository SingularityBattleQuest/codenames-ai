package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DynamoDBTable         string
	LocalHTTP             bool
	DynamoDBLocalEndpoint string
}

func Load() (Config, error) {
	cfg := Config{}

	cfg.DynamoDBTable = strings.TrimSpace(os.Getenv("DYNAMODB_TABLE"))
	if cfg.DynamoDBTable == "" {
		return Config{}, fmt.Errorf("DYNAMODB_TABLE environment variable is required")
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("LOCAL_HTTP"))) {
	case "1", "true", "yes", "on":
		cfg.LocalHTTP = true
	}


	// Development
	if val, ok := os.LookupEnv("DYNAMODB_LOCAL_ENDPOINT"); ok {
		cfg.DynamoDBLocalEndpoint = strings.TrimSpace(val)
	}
	if cfg.DynamoDBLocalEndpoint == "" && cfg.LocalHTTP {
		cfg.DynamoDBLocalEndpoint = "http://127.0.0.1:8000"
	}

	return cfg, nil
}
