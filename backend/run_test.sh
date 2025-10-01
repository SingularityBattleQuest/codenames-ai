#!/bin/bash
DYNAMODB_LOCAL_ENDPOINT=http://codenames-ai-dynamodb:8000
GOCACHE=/tmp/go-build

go test ./internal/infrastructure/dynamodb -run Local
