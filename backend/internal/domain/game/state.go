package game

import (
	"time"
)

// NewGameState bootstraps a fresh room using the provided seed and word list.
func NewGameState(roomID string, seed int64, words []string, now time.Time) (GameState, error) {
	cards, startingTeam, err := GenerateBoard(seed, words)
	if err != nil {
		return GameState{}, err
	}

	redRemaining := countAgents(cards, TeamRed)
	blueRemaining := countAgents(cards, TeamBlue)

	state := GameState{
		RoomID:        roomID,
		Seed:          seed,
		Board:         cards,
		Phase:         PhaseWaitingForHint,
		CurrentTurn:   startingTeam,
		RedRemaining:  redRemaining,
		BlueRemaining: blueRemaining,
		Participants:  make(map[string]Participant),
		Version:       1,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return state, nil
}

func countAgents(cards []Card, team Team) int {
	count := 0
	for _, card := range cards {
		switch card.Affiliation {
		case AffiliationRedAgent:
			if team == TeamRed {
				count++
			}
		case AffiliationBlueAgent:
			if team == TeamBlue {
				count++
			}
		}
	}
	return count
}

// Clone performs a deep copy of the state to avoid accidental mutation across layers.
func (s GameState) Clone() GameState {
	copied := s
	copied.Board = make([]Card, len(s.Board))
	copy(copied.Board, s.Board)

	copied.Participants = make(map[string]Participant, len(s.Participants))
	for k, v := range s.Participants {
		copied.Participants[k] = v
	}

	if s.Hint != nil {
		hint := *s.Hint
		copied.Hint = &hint
	}

	return copied
}
