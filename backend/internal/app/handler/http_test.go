package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"backend/internal/app/service"
	"backend/internal/domain/game"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/require"
)

func TestHandleCreateRoom(t *testing.T) {
	repo := newMemoryRepository()
	svc := service.NewGameService(repo,
		service.WithWordProvider(testWords),
		service.WithClock(func() time.Time { return fixedTime() }),
	)
	h := NewAPIGatewayHandler(svc)

	resp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/rooms",
		Body:       `{"roomId":"room-handler","seed":1}`,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var payload struct {
		State game.GameState `json:"state"`
	}
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &payload))
	require.Equal(t, "room-handler", payload.State.RoomID)
}

func TestHandleOptionsRequest(t *testing.T) {
	repo := newMemoryRepository()
	svc := service.NewGameService(repo,
		service.WithWordProvider(testWords),
		service.WithClock(func() time.Time { return fixedTime() }),
	)
	h := NewAPIGatewayHandler(svc)

	resp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodOptions,
		Path:       "/rooms/any",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.Equal(t, "*", resp.Headers["Access-Control-Allow-Origin"])
	require.Contains(t, resp.Headers["Access-Control-Allow-Methods"], http.MethodGet)
}

func TestHandleJoinAndGetRoom(t *testing.T) {
	repo := newMemoryRepository()
	svc := service.NewGameService(repo,
		service.WithWordProvider(testWords),
		service.WithClock(func() time.Time { return fixedTime() }),
	)
	h := NewAPIGatewayHandler(svc)

	_, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/rooms",
		Body:       `{"roomId":"join-room","seed":2}`,
	})
	require.NoError(t, err)

	joinResp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/rooms/join-room/participants",
		Body:       `{"id":"p1","name":"Alice","team":"red","role":"spymaster"}`,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, joinResp.StatusCode)

	getResp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/rooms/join-room",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, getResp.StatusCode)

	var payload struct {
		State game.GameState `json:"state"`
	}
	require.NoError(t, json.Unmarshal([]byte(getResp.Body), &payload))
	require.Contains(t, payload.State.Participants, "p1")
}

func TestHandleRuleViolation(t *testing.T) {
	repo := newMemoryRepository()
	svc := service.NewGameService(repo,
		service.WithWordProvider(testWords),
		service.WithClock(func() time.Time { return fixedTime() }),
	)
	h := NewAPIGatewayHandler(svc)

	_, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/rooms",
		Body:       `{"roomId":"rule-room","seed":3}`,
	})
	require.NoError(t, err)

	hintResp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/rooms/rule-room/hint",
		Body:       `{"actorId":"missing","word":"test","count":1}`,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, hintResp.StatusCode)

	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(hintResp.Body), &payload))
	require.Equal(t, "rule_violation", payload.Error.Code)
}

func TestHandleNotFound(t *testing.T) {
	repo := newMemoryRepository()
	svc := service.NewGameService(repo,
		service.WithWordProvider(testWords),
		service.WithClock(func() time.Time { return fixedTime() }),
	)
	h := NewAPIGatewayHandler(svc)

	resp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/rooms/unknown",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func fixedTime() time.Time {
	return time.Unix(1700000000, 0)
}

func testWords() []string {
	words := make([]string, 0, 32)
	for i := 0; i < 32; i++ {
		words = append(words, fmt.Sprintf("WORD%02d", i))
	}
	return words
}

type memoryRepository struct {
	mu     sync.RWMutex
	states map[string]game.GameState
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{states: make(map[string]game.GameState)}
}

func (r *memoryRepository) Get(_ context.Context, roomID string) (game.GameState, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	state, ok := r.states[roomID]
	if !ok {
		return game.GameState{}, &service.ErrNotFound{RoomID: roomID}
	}
	return state.Clone(), nil
}

func (r *memoryRepository) Put(_ context.Context, state game.GameState, expectedVersion int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, exists := r.states[state.RoomID]
	if expectedVersion == 0 {
		if exists {
			return &service.ErrVersionConflict{RoomID: state.RoomID}
		}
	} else {
		if !exists || current.Version != expectedVersion {
			return &service.ErrVersionConflict{RoomID: state.RoomID}
		}
	}

	r.states[state.RoomID] = state.Clone()
	return nil
}
