package dynamodb

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"backend/internal/app/service"
	"backend/internal/domain/game"
	"backend/internal/domain/words"

	aws "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"
)

func TestGameRepositoryWithDynamoDBLocal(t *testing.T) {
	client := newLocalClient(t)
	ctx := context.Background()

	tableName := fmt.Sprintf("codenames_test_%d", time.Now().UnixNano())
	createTable(ctx, t, client, tableName)
	t.Cleanup(func() {
		_, _ = client.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(tableName)})
	})

	repo := NewGameRepository(client, tableName)

	now := time.Unix(1700000000, 0)
	seed := int64(42)
	state, err := game.NewGameState("room-local", seed, words.Copy(), now)
	require.NoError(t, err)

	require.NoError(t, repo.Put(ctx, state, 0))

	loaded, err := repo.Get(ctx, state.RoomID)
	require.NoError(t, err)
	require.Equal(t, state.RoomID, loaded.RoomID)
	require.Equal(t, state.Version, loaded.Version)
	require.Equal(t, len(state.Board), len(loaded.Board))

	updated := loaded.Clone()
	updated.Version = loaded.Version + 1
	updated.UpdatedAt = loaded.UpdatedAt.Add(time.Second)

	require.NoError(t, repo.Put(ctx, updated, loaded.Version))

	err = repo.Put(ctx, loaded, loaded.Version)
	require.Error(t, err)
	require.True(t, service.IsVersionConflict(err))
}

func newLocalClient(t *testing.T) *dynamodb.Client {
	endpoint := os.Getenv("DYNAMODB_LOCAL_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:8000"
	}

	resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:           endpoint,
			PartitionID:   "aws",
			SigningRegion: "us-west-2",
		}, nil
	})

	cfg := aws.Config{
		Region:                      "us-west-2",
		Credentials:                 credentials.NewStaticCredentialsProvider("dummy", "dummy", ""),
		EndpointResolverWithOptions: resolver,
	}

	client := dynamodb.NewFromConfig(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if _, err := client.ListTables(ctx, &dynamodb.ListTablesInput{}); err != nil {
		t.Skipf("DynamoDB Local が %s で起動していないためスキップします: %v", endpoint, err)
	}

	return client
}

func createTable(ctx context.Context, t *testing.T, client *dynamodb.Client, tableName string) {
	_, err := client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("room_id"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("room_id"), KeyType: types.KeyTypeHash},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		t.Fatalf("テーブル作成に失敗しました: %v", err)
	}

	waiter := dynamodb.NewTableExistsWaiter(client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(tableName)}, 15*time.Second); err != nil {
		t.Fatalf("テーブルがACTIVEになりませんでした: %v", err)
	}
}
