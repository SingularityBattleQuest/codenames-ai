package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DynamoDBTable string
	LocalHTTP     bool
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

	return cfg, nil
}
