package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"backend/internal/domain/game"
	"backend/internal/domain/words"
)

// GameRepository abstracts persistence operations for room state.
type GameRepository interface {
	Get(ctx context.Context, roomID string) (game.GameState, error)
	Put(ctx context.Context, state game.GameState, expectedVersion int64) error
}

// GameService orchestrates game flows and persistence.
type GameService struct {
	repo         GameRepository
	wordProvider func() []string
	now          func() time.Time
	idGenerator  func() (string, error)
}

// CreateRoomInput describes the payload for room creation.
type CreateRoomInput struct {
	RoomID string
	Seed   *int64
}

// JoinRoomInput registers or updates a participant.
type JoinRoomInput struct {
	RoomID      string
	Participant game.Participant
}

// SubmitHintInput captures a hint request.
type SubmitHintInput struct {
	RoomID string
	Actor  string
	Word   string
	Count  int
}

// SubmitGuessInput captures a guess request.
type SubmitGuessInput struct {
	RoomID string
	Actor  string
	Word   string
}

// EndTurnInput captures an end turn action.
type EndTurnInput struct {
	RoomID string
	Actor  string
}

// GuessResponse includes the updated state and outcome after a guess.
type GuessResponse struct {
	State   game.GameState
	Outcome game.GuessOutcome
}

// NewGameService wires together dependencies with sensible defaults.
func NewGameService(repo GameRepository, opts ...func(*GameService)) *GameService {
	svc := &GameService{
		repo: repo,
		wordProvider: func() []string {
			return words.Copy()
		},
		now: func() time.Time {
			return time.Now().UTC()
		},
		idGenerator: defaultRoomID,
	}

	for _, opt := range opts {
		opt(svc)
	}

	return svc
}

// WithWordProvider overrides the default word list.
func WithWordProvider(provider func() []string) func(*GameService) {
	return func(s *GameService) {
		if provider != nil {
			s.wordProvider = provider
		}
	}
}

// WithClock overrides the default clock (UTC now) for testing.
func WithClock(clock func() time.Time) func(*GameService) {
	return func(s *GameService) {
		if clock != nil {
			s.now = clock
		}
	}
}

// WithIDGenerator overrides the default room id generator.
func WithIDGenerator(gen func() (string, error)) func(*GameService) {
	return func(s *GameService) {
		if gen != nil {
			s.idGenerator = gen
		}
	}
}

// CreateRoom creates and persists a new room state.
func (s *GameService) CreateRoom(ctx context.Context, input CreateRoomInput) (game.GameState, error) {
	roomID := strings.TrimSpace(input.RoomID)
	if roomID == "" {
		var err error
		roomID, err = s.idGenerator()
		if err != nil {
			return game.GameState{}, err
		}
	}

	seed := int64(0)
	if input.Seed != nil {
		seed = *input.Seed
	} else {
		seed = game.SeedFromTime(s.now())
	}

	state, err := game.NewGameState(roomID, seed, s.wordProvider(), s.now())
	if err != nil {
		return game.GameState{}, err
	}

	if err := s.repo.Put(ctx, state, 0); err != nil {
		return game.GameState{}, err
	}

	return state, nil
}

// GetRoom loads the current state for the given id.
func (s *GameService) GetRoom(ctx context.Context, roomID string) (game.GameState, error) {
	return s.repo.Get(ctx, roomID)
}

// JoinRoom assigns a participant to a role/team.
func (s *GameService) JoinRoom(ctx context.Context, input JoinRoomInput) (game.GameState, error) {
	state, err := s.repo.Get(ctx, input.RoomID)
	if err != nil {
		return game.GameState{}, err
	}

	prevVersion := state.Version
	next, err := game.AssignParticipant(state, input.Participant, s.now())
	if err != nil {
		return game.GameState{}, err
	}

	if err := s.repo.Put(ctx, next, prevVersion); err != nil {
		return game.GameState{}, err
	}

	return next, nil
}

// SubmitHint handles the spymaster hint action.
func (s *GameService) SubmitHint(ctx context.Context, input SubmitHintInput) (game.GameState, error) {
	state, err := s.repo.Get(ctx, input.RoomID)
	if err != nil {
		return game.GameState{}, err
	}

	prevVersion := state.Version
	next, err := game.ApplyHint(state, input.Actor, input.Word, input.Count, s.now())
	if err != nil {
		return game.GameState{}, err
	}

	if err := s.repo.Put(ctx, next, prevVersion); err != nil {
		return game.GameState{}, err
	}

	return next, nil
}

// SubmitGuess resolves a guess from an operator.
func (s *GameService) SubmitGuess(ctx context.Context, input SubmitGuessInput) (GuessResponse, error) {
	state, err := s.repo.Get(ctx, input.RoomID)
	if err != nil {
		return GuessResponse{}, err
	}

	prevVersion := state.Version
	next, outcome, err := game.ApplyGuess(state, input.Actor, input.Word, s.now())
	if err != nil {
		return GuessResponse{}, err
	}

	if err := s.repo.Put(ctx, next, prevVersion); err != nil {
		return GuessResponse{}, err
	}

	return GuessResponse{State: next, Outcome: outcome}, nil
}

// EndTurn finalises the current turn voluntarily.
func (s *GameService) EndTurn(ctx context.Context, input EndTurnInput) (game.GameState, error) {
	state, err := s.repo.Get(ctx, input.RoomID)
	if err != nil {
		return game.GameState{}, err
	}

	prevVersion := state.Version
	next, err := game.ApplyEndTurn(state, input.Actor, s.now())
	if err != nil {
		return game.GameState{}, err
	}

	if err := s.repo.Put(ctx, next, prevVersion); err != nil {
		return game.GameState{}, err
	}

	return next, nil
}

func defaultRoomID() (string, error) {
	buffer := make([]byte, 5)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	// 5 bytes => 10 hex chars, remove visually similar chars by mapping to safe alphabet.
	hexStr := strings.ToUpper(hex.EncodeToString(buffer))
	digest := strings.Map(func(r rune) rune {
		switch r {
		case '0':
			return 'Z'
		case '1':
			return 'Y'
		case 'O':
			return 'X'
		case 'L':
			return 'W'
		default:
			return r
		}
	}, hexStr)
	return digest[:10], nil
}
