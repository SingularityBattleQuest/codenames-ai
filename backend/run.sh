#!/bin/bash
export DYNAMODB_TABLE="dev-codenames"
export LOCAL_HTTP="true"
export DYNAMODB_LOCAL_ENDPOINT="http://codenames-ai-dynamodb:8000"

go run ./cmd/backend/main.go
