package game

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGenerateBoardDistribution(t *testing.T) {
	cards, starting, err := GenerateBoard(42, []string{
		"ONE", "TWO", "THREE", "FOUR", "FIVE",
		"SIX", "SEVEN", "EIGHT", "NINE", "TEN",
		"ELEVEN", "TWELVE", "THIRTEEN", "FOURTEEN", "FIFTEEN",
		"SIXTEEN", "SEVENTEEN", "EIGHTEEN", "NINETEEN", "TWENTY",
		"TWENTYONE", "TWENTYTWO", "TWENTYTHREE", "TWENTYFOUR", "TWENTYFIVE",
		"TWENTYSIX", "TWENTYSEVEN",
	})
	require.NoError(t, err)
	require.Len(t, cards, BoardWordCount)
	require.True(t, starting == TeamRed || starting == TeamBlue)

	red := 0
	blue := 0
	bystanders := 0
	assassins := 0
	for _, card := range cards {
		switch card.Affiliation {
		case AffiliationRedAgent:
			red++
		case AffiliationBlueAgent:
			blue++
		case AffiliationBystander:
			bystanders++
		case AffiliationAssassin:
			assassins++
		default:
			t.Fatalf("unknown affiliation %v", card.Affiliation)
		}
	}

	if starting == TeamRed {
		require.Equal(t, 9, red)
		require.Equal(t, 8, blue)
	} else {
		require.Equal(t, 8, red)
		require.Equal(t, 9, blue)
	}
	require.Equal(t, 7, bystanders)
	require.Equal(t, 1, assassins)
}

func TestApplyHintAndGuessHappyPath(t *testing.T) {
	seed := int64(123)
	now := time.Unix(1700000000, 0)
	state, err := NewGameState("room", seed, []string{
		"ALPHA", "BETA", "GAMMA", "DELTA", "EPSILON",
		"ZETA", "ETA", "THETA", "IOTA", "KAPPA",
		"LAMBDA", "MU", "NU", "XI", "OMICRON",
		"PI", "RHO", "SIGMA", "TAU", "UPSILON",
		"PHI", "CHI", "PSI", "OMEGA", "OMEGA2",
		"OMEGA3", "OMEGA4",
	}, now)
	require.NoError(t, err)

	// register participants
	state, err = AssignParticipant(state, Participant{ID: "s", Team: state.CurrentTurn, Role: RoleSpymaster}, now)
	require.NoError(t, err)
	state, err = AssignParticipant(state, Participant{ID: "o", Team: state.CurrentTurn, Role: RoleOperator}, now)
	require.NoError(t, err)

	hintState, err := ApplyHint(state, "s", "greek", 2, now)
	require.NoError(t, err)
	require.Equal(t, PhaseWaitingForGuess, hintState.Phase)
	require.NotNil(t, hintState.Hint)
	require.Equal(t, 3, hintState.Hint.RemainingGuesses)

	var teamWord string
	for _, card := range hintState.Board {
		if card.Affiliation == AffiliationRedAgent && state.CurrentTurn == TeamRed {
			teamWord = card.Word
			break
		}
		if card.Affiliation == AffiliationBlueAgent && state.CurrentTurn == TeamBlue {
			teamWord = card.Word
			break
		}
	}
	require.NotEmpty(t, teamWord)

	guessState, outcome, err := ApplyGuess(hintState, "o", teamWord, now)
	require.NoError(t, err)
	require.False(t, outcome.TurnEnded)
	foundRevealed := false
	for _, card := range guessState.Board {
		if strings.EqualFold(card.Word, teamWord) {
			foundRevealed = card.Revealed
			break
		}
	}
	require.True(t, foundRevealed)

	if guessState.CurrentTurn == state.CurrentTurn {
		require.Equal(t, PhaseWaitingForGuess, guessState.Phase)
		require.NotNil(t, guessState.Hint)
		require.Equal(t, 2, guessState.Hint.RemainingGuesses)
	}
}

func TestGuessAssassinEndsGame(t *testing.T) {
	seed := int64(555)
	now := time.Unix(1700000000, 0)
	words := []string{
		"A", "B", "C", "D", "E", "F", "G", "H", "I", "J",
		"K", "L", "M", "N", "O", "P", "Q", "R", "S", "T",
		"U", "V", "W", "X", "Y", "Z", "AA",
	}
	state, err := NewGameState("room", seed, words, now)
	require.NoError(t, err)

	// register both roles on active team
	state, err = AssignParticipant(state, Participant{ID: "s", Team: state.CurrentTurn, Role: RoleSpymaster}, now)
	require.NoError(t, err)
	state, err = AssignParticipant(state, Participant{ID: "o", Team: state.CurrentTurn, Role: RoleOperator}, now)
	require.NoError(t, err)

	hintState, err := ApplyHint(state, "s", "boom", 0, now)
	require.NoError(t, err)

	var assassinWord string
	for _, card := range hintState.Board {
		if card.Affiliation == AffiliationAssassin {
			assassinWord = card.Word
			break
		}
	}
	require.NotEmpty(t, assassinWord)

	finalState, _, err := ApplyGuess(hintState, "o", assassinWord, now)
	require.NoError(t, err)
	require.Equal(t, PhaseComplete, finalState.Phase)
	require.NotNil(t, finalState.Winner)
	require.Equal(t, state.CurrentTurn.Opponent(), *finalState.Winner)
}

func TestAssignParticipantRejectsSecondSpymaster(t *testing.T) {
	seed := int64(777)
	now := time.Unix(1700000000, 0)
	state, err := NewGameState("room", seed, []string{
		"A", "B", "C", "D", "E", "F", "G", "H", "I", "J",
		"K", "L", "M", "N", "O", "P", "Q", "R", "S", "T",
		"U", "V", "W", "X", "Y", "Z", "AA",
	}, now)
	require.NoError(t, err)

	state, err = AssignParticipant(state, Participant{ID: "one", Team: TeamRed, Role: RoleSpymaster}, now)
	require.NoError(t, err)

	_, err = AssignParticipant(state, Participant{ID: "two", Team: TeamRed, Role: RoleSpymaster}, now)
	require.Error(t, err)
	require.True(t, IsRuleError(err))
}
