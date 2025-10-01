#!/bin/bash
docker network create codenames-ai-network
docker rm -f codenames-ai-dynamodb
docker run -td -p 8000:8000 --name codenames-ai-dynamodb --network codenames-ai-network amazon/dynamodb-local
docker network connect codenames-ai-network codenames-ai
