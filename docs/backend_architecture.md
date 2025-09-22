# Codenames Backend Architecture

## Overview
The backend is designed for AWS serverless primitives to minimize idle cost while keeping the game logic authoritative. Requests flow through Amazon API Gateway (HTTP API) into a single Go Lambda function. Game state is stored per room inside DynamoDB. Static frontend assets are served via S3 + CloudFront.

```
Client (polling 2-3s) → API Gateway (HTTP) → Lambda (Go) ↔ DynamoDB
                                                    ↕
                                           Future: API Gateway WebSocket
```

### Components
- **Lambda (`backend-handler`)**: Contains HTTP routing and orchestrates game actions. Can later be split into multiple functions if needed.
- **DynamoDB table (`codenames_rooms`)**: HASH key `room_id`. Stores the full serialized game state and version counter for optimistic locking.
- **CloudWatch Alarms**: Monitor Lambda errors, DynamoDB conditional check failures, and API Gateway 5XX as primary SLO signals.
- **S3 + CloudFront**: Hosts the static frontend. Not covered by the Go backend repository.

## Data Model
A single DynamoDB item tracks one room:

| Attribute        | Type    | Notes                                      |
|------------------|---------|--------------------------------------------|
| `room_id`        | String  | Partition key.                             |
| `version`        | Number  | Optimistic lock, incremented on each write.|
| `state`          | String  | JSON-encoded `GameState`.                  |
| `updated_at`     | Number  | Unix epoch millis for TTL/metrics.         |
| `seed`           | Number  | Random seed that generated the board.      |

`GameState` captures board layout, remaining cards per team, current phase, hint context, and participant assignments. The board is derived from `seed` and a shared word list to keep generation pure.

## API Surface (HTTP Polling)
All responses contain the latest serialized `GameState`. Clients poll `GET /rooms/{roomId}` for synchronization.

| Method | Path                          | Description                              |
|--------|------------------------------|------------------------------------------|
| POST   | `/rooms`                      | Create room, return `roomId` and state.  |
| POST   | `/rooms/{roomId}/participants`| Join room or update role assignment.     |
| GET    | `/rooms/{roomId}`             | Fetch current state.                     |
| POST   | `/rooms/{roomId}/hint`        | Spymaster submits hint + count.          |
| POST   | `/rooms/{roomId}/guess`       | Operator submits guess word.             |
| POST   | `/rooms/{roomId}/end-turn`    | Operator ends turn voluntarily.          |

## Game Flow
1. **Room creation** seeds the board and initializes counts (9 vs 8 agents, assassin, neutrals) based on a deterministic RNG.
2. **Participants** register their team and role. Server enforces one spymaster per team and prevents conflicting role changes mid-turn.
3. **Hint Phase**: Current team spymaster calls `POST /hint`. State transitions to `WAITING_FOR_GUESSES` with `remaining_guesses = hint.count + 1`.
4. **Guess Phase**: Operators call `POST /guess`. Board cards flip to revealed. The phase ends on:
   - Exhausted guesses (`remaining == 0`)
   - Neutral or opposing card guessed
   - Voluntary `end-turn`
   - Assassin guess (immediate loss)
5. **Victory** is detected when a team has zero unrevealed agents or hits the assassin.

## Extensibility
- **WebSocket push**: Add a DynamoDB Stream → Lambda to publish room updates over an API Gateway WebSocket connection or integrate with EventBridge Pipes.
- **High contention**: Introduce SQS FIFO as a write queue. Each message processes one action, guaranteeing order without manual retries.
- **Analytics**: Emit game lifecycle events to CloudWatch Logs or Firehose for further analysis.

This document mirrors the code structure under `internal/domain`, `internal/app`, and `internal/infrastructure` to keep architecture and implementation aligned.

## 開発メモ
- 単体テスト: ``GOCACHE=/tmp/go-build go test ./...``
- ローカルHTTP: ``LOCAL_HTTP=1 DYNAMODB_TABLE=local go run ./cmd/backend``（DynamoDB部分はメモリに差し替えていないため、実運用時はローカルDynamoDBかスタブを準備する）
- AWS IAM/テーブル作成は別途IaCで管理する想定。
- DynamoDB Local: ``docker run -p 8000:8000 amazon/dynamodb-local`` などで起動後、``DYNAMODB_LOCAL_ENDPOINT=http://127.0.0.1:8000 GOCACHE=/tmp/go-build go test ./internal/infrastructure/dynamodb -run Local`` を実行するとリポジトリの統合テストが流れる（起動していない場合は自動的にスキップされる）。
