#!/bin/bash
docker network create codenames-ai-network
docker rm -f codenames-ai-dynamodb
docker run -td -p 8000:8000 --name codenames-ai-dynamodb --network codenames-ai-network amazon/dynamodb-local
docker network connect codenames-ai-network codenames-ai

# 動作確認
aws dynamodb list-tables --endpoint-url http://localhost:8000

# テーブル作成（オンデマンド課金相当の簡易指定）
aws dynamodb create-table \
  --table-name dev-codenames \
  --attribute-definitions AttributeName=room_id,AttributeType=S \
  --key-schema AttributeName=room_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --endpoint-url http://localhost:8000
