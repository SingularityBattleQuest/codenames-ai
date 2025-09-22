package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"backend/internal/domain/game"

	"github.com/stretchr/testify/require"
)

func TestCreateRoomGeneratesIDWhenMissing(t *testing.T) {
	repo := newMemoryRepository()
	now := time.Unix(1700000000, 0)
	svc := NewGameService(repo,
		WithWordProvider(testWords),
		WithClock(func() time.Time { return now }),
		WithIDGenerator(func() (string, error) { return "ROOM123", nil }),
	)

	state, err := svc.CreateRoom(context.Background(), CreateRoomInput{})
	require.NoError(t, err)
	require.Equal(t, "ROOM123", state.RoomID)
	require.Equal(t, int64(1), state.Version)
	require.Len(t, state.Board, game.BoardWordCount)

	snapshot := repo.Snapshot()
	require.Contains(t, snapshot, "ROOM123")
}

func TestJoinHintGuessFlow(t *testing.T) {
	repo := newMemoryRepository()
	now := time.Unix(1700000000, 0)
	svc := NewGameService(repo,
		WithWordProvider(testWords),
		WithClock(func() time.Time { return now }),
		WithIDGenerator(func() (string, error) { return "ROOMFLOW", nil }),
	)

	state, err := svc.CreateRoom(context.Background(), CreateRoomInput{Seed: int64Ptr(42)})
	require.NoError(t, err)

	activeTeam := state.CurrentTurn

	state, err = svc.JoinRoom(context.Background(), JoinRoomInput{
		RoomID:      state.RoomID,
		Participant: game.Participant{ID: "spy", Team: activeTeam, Role: game.RoleSpymaster},
	})
	require.NoError(t, err)

	state, err = svc.JoinRoom(context.Background(), JoinRoomInput{
		RoomID:      state.RoomID,
		Participant: game.Participant{ID: "op", Team: activeTeam, Role: game.RoleOperator},
	})
	require.NoError(t, err)
	require.Len(t, state.Participants, 2)

	hintState, err := svc.SubmitHint(context.Background(), SubmitHintInput{
		RoomID: state.RoomID,
		Actor:  "spy",
		Word:   "signal",
		Count:  2,
	})
	require.NoError(t, err)
	require.Equal(t, game.PhaseWaitingForGuess, hintState.Phase)
	require.NotNil(t, hintState.Hint)

	teamWord := findTeamWord(hintState.Board, activeTeam)
	require.NotEmpty(t, teamWord)

	guessResult, err := svc.SubmitGuess(context.Background(), SubmitGuessInput{
		RoomID: state.RoomID,
		Actor:  "op",
		Word:   teamWord,
	})
	require.NoError(t, err)
	found := false
	for _, card := range guessResult.State.Board {
		if strings.EqualFold(card.Word, guessResult.Outcome.CardRevealed.Word) {
			require.True(t, card.Revealed)
			found = true
			break
		}
	}
	require.True(t, found)
	stored, err := repo.Get(context.Background(), state.RoomID)
	require.NoError(t, err)
	require.Equal(t, guessResult.State.Version, stored.Version)
}

func TestEndTurnRuleViolation(t *testing.T) {
	repo := newMemoryRepository()
	now := time.Unix(1700000000, 0)
	svc := NewGameService(repo,
		WithWordProvider(testWords),
		WithClock(func() time.Time { return now }),
		WithIDGenerator(func() (string, error) { return "ROOMEND", nil }),
	)

	state, err := svc.CreateRoom(context.Background(), CreateRoomInput{Seed: int64Ptr(21)})
	require.NoError(t, err)

	_, err = svc.EndTurn(context.Background(), EndTurnInput{RoomID: state.RoomID, Actor: "nobody"})
	require.Error(t, err)
	require.True(t, game.IsRuleError(err))
}

func testWords() []string {
	words := make([]string, 0, 32)
	for i := 0; i < 32; i++ {
		words = append(words, fmt.Sprintf("WORD%02d", i))
	}
	return words
}

func int64Ptr(v int64) *int64 {
	return &v
}

func findTeamWord(cards []game.Card, team game.Team) string {
	for _, card := range cards {
		if team == game.TeamRed && card.Affiliation == game.AffiliationRedAgent {
			return card.Word
		}
		if team == game.TeamBlue && card.Affiliation == game.AffiliationBlueAgent {
			return card.Word
		}
	}
	return ""
}

type memoryRepository struct {
	mu     sync.RWMutex
	states map[string]game.GameState
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{states: make(map[string]game.GameState)}
}

func (r *memoryRepository) Snapshot() map[string]game.GameState {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make(map[string]game.GameState, len(r.states))
	for k, v := range r.states {
		out[k] = v.Clone()
	}
	return out
}

func (r *memoryRepository) Get(_ context.Context, roomID string) (game.GameState, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	state, ok := r.states[roomID]
	if !ok {
		return game.GameState{}, &ErrNotFound{RoomID: roomID}
	}
	return state.Clone(), nil
}

func (r *memoryRepository) Put(_ context.Context, state game.GameState, expectedVersion int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, exists := r.states[state.RoomID]
	if expectedVersion == 0 {
		if exists {
			return &ErrVersionConflict{RoomID: state.RoomID}
		}
	} else {
		if !exists || current.Version != expectedVersion {
			return &ErrVersionConflict{RoomID: state.RoomID}
		}
	}

	r.states[state.RoomID] = state.Clone()
	return nil
}
