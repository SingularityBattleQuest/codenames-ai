package dynamodb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"backend/internal/app/service"
	"backend/internal/domain/game"

	aws "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// GameRepository persists game state to DynamoDB.
type GameRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewGameRepository constructs a repository with the provided client and table name.
func NewGameRepository(client *dynamodb.Client, tableName string) *GameRepository {
	return &GameRepository{client: client, tableName: tableName}
}

// Get loads the game state for a room id using a strongly consistent read.
func (r *GameRepository) Get(ctx context.Context, roomID string) (game.GameState, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(r.tableName),
		ConsistentRead: aws.Bool(true),
		Key: map[string]types.AttributeValue{
			"room_id": &types.AttributeValueMemberS{Value: roomID},
		},
	})
	if err != nil {
		return game.GameState{}, fmt.Errorf("dynamodb get: %w", err)
	}

	if out.Item == nil {
		return game.GameState{}, &service.ErrNotFound{RoomID: roomID}
	}

	var item storedGame
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return game.GameState{}, fmt.Errorf("dynamodb unmarshal: %w", err)
	}

	var state game.GameState
	if err := json.Unmarshal([]byte(item.StateJSON), &state); err != nil {
		return game.GameState{}, fmt.Errorf("state decode: %w", err)
	}

	state.Version = item.Version

	return state, nil
}

// Put writes the game state with optimistic locking based on expectedVersion (0 for create).
func (r *GameRepository) Put(ctx context.Context, state game.GameState, expectedVersion int64) error {
	payload, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("state encode: %w", err)
	}

	item := storedGame{
		RoomID:    state.RoomID,
		Version:   state.Version,
		StateJSON: string(payload),
		UpdatedAt: state.UpdatedAt.UnixMilli(),
		Seed:      state.Seed,
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("dynamodb marshal: %w", err)
	}

	input := &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(room_id)"),
	}

	if expectedVersion > 0 {
		input.ConditionExpression = aws.String("version = :expected")
		input.ExpressionAttributeValues = map[string]types.AttributeValue{
			":expected": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", expectedVersion)},
		}
	}

	if _, err := r.client.PutItem(ctx, input); err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return &service.ErrVersionConflict{RoomID: state.RoomID}
		}
		return fmt.Errorf("dynamodb put: %w", err)
	}

	return nil
}

// storedGame mirrors the DynamoDB item schema.
type storedGame struct {
	RoomID    string `dynamodbav:"room_id"`
	Version   int64  `dynamodbav:"version"`
	StateJSON string `dynamodbav:"state"`
	UpdatedAt int64  `dynamodbav:"updated_at"`
	Seed      int64  `dynamodbav:"seed"`
}
