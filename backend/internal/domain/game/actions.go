package game

import (
	"strings"
	"time"
)

// AssignParticipant registers or updates a participant's role.
func AssignParticipant(state GameState, participant Participant, now time.Time) (GameState, error) {
	if participant.ID == "" {
		return state, NewRuleError("invalid_participant", "participant id is required")
	}
	if participant.Team != TeamRed && participant.Team != TeamBlue {
		return state, NewRuleError("invalid_team", "team must be red or blue")
	}
	if participant.Role != RoleSpymaster && participant.Role != RoleOperator {
		return state, NewRuleError("invalid_role", "role must be spymaster or operator")
	}

	next := state.Clone()

	existing, ok := next.Participants[participant.ID]
	if ok {
		// Preserve join timestamp
		participant.JoinedAt = existing.JoinedAt
	} else {
		participant.JoinedAt = now
	}

	if participant.Role == RoleSpymaster {
		for id, other := range next.Participants {
			if id == participant.ID {
				continue
			}
			if other.Team == participant.Team && other.Role == RoleSpymaster {
				return state, NewRuleError("spymaster_conflict", "team already has a spymaster")
			}
		}
	}

	next.Participants[participant.ID] = participant
	next.Version++
	next.UpdatedAt = now

	return next, nil
}

// ApplyHint transitions the state into the guess phase when the active team's spymaster submits a hint.
func ApplyHint(state GameState, actorID, word string, count int, now time.Time) (GameState, error) {
	if state.Phase != PhaseWaitingForHint {
		return state, NewRuleError("invalid_phase", "cannot submit hint right now")
	}
	if state.Winner != nil {
		return state, NewRuleError("game_complete", "game already finished")
	}
	if count < 0 {
		return state, NewRuleError("invalid_count", "hint count cannot be negative")
	}

	participant, ok := state.Participants[actorID]
	if !ok {
		return state, NewRuleError("participant_not_found", "participant must join before acting")
	}
	if participant.Role != RoleSpymaster {
		return state, NewRuleError("role_violation", "only spymaster can give hints")
	}
	if participant.Team != state.CurrentTurn {
		return state, NewRuleError("wrong_team", "spymaster must belong to the active team")
	}
	if strings.TrimSpace(word) == "" {
		return state, NewRuleError("invalid_hint", "hint word cannot be empty")
	}

	next := state.Clone()
	next.Phase = PhaseWaitingForGuess
	next.Hint = &Hint{
		Word:             strings.TrimSpace(word),
		Count:            count,
		RemainingGuesses: count + 1,
		GivenBy:          actorID,
		GivenAt:          now,
	}
	next.Version++
	next.UpdatedAt = now

	return next, nil
}

// GuessOutcome details what happened after applying a guess.
type GuessOutcome struct {
	CardRevealed Card
	TurnEnded    bool
}

// ApplyGuess resolves a guess from an operator.
func ApplyGuess(state GameState, actorID, word string, now time.Time) (GameState, GuessOutcome, error) {
	if state.Phase != PhaseWaitingForGuess {
		return state, GuessOutcome{}, NewRuleError("invalid_phase", "cannot guess right now")
	}
	if state.Winner != nil {
		return state, GuessOutcome{}, NewRuleError("game_complete", "game already finished")
	}
	if state.Hint == nil {
		return state, GuessOutcome{}, NewRuleError("no_hint", "no active hint for guesses")
	}

	participant, ok := state.Participants[actorID]
	if !ok {
		return state, GuessOutcome{}, NewRuleError("participant_not_found", "participant must join before acting")
	}
	if participant.Role != RoleOperator {
		return state, GuessOutcome{}, NewRuleError("role_violation", "only operators can guess")
	}
	if participant.Team != state.CurrentTurn {
		return state, GuessOutcome{}, NewRuleError("wrong_team", "operator must belong to the active team")
	}

	index := -1
	for i, card := range state.Board {
		if strings.EqualFold(card.Word, word) {
			index = i
			break
		}
	}
	if index == -1 {
		return state, GuessOutcome{}, NewRuleError("unknown_word", "word is not on the board")
	}
	if state.Board[index].Revealed {
		return state, GuessOutcome{}, NewRuleError("already_revealed", "word already revealed")
	}

	next := state.Clone()
	card := next.Board[index]
	card.Revealed = true
	next.Board[index] = card

	hint := *next.Hint
	hint.RemainingGuesses--
	if hint.RemainingGuesses < 0 {
		return state, GuessOutcome{}, NewRuleError("guess_limit", "no guesses remaining")
	}
	next.Hint = &hint

	turnEnds := false

	switch card.Affiliation {
	case AffiliationRedAgent:
		if next.RedRemaining > 0 {
			next.RedRemaining--
		}
	case AffiliationBlueAgent:
		if next.BlueRemaining > 0 {
			next.BlueRemaining--
		}
	case AffiliationAssassin:
		opponent := participant.Team.Opponent()
		next.Winner = &opponent
		next.Phase = PhaseComplete
		next.Hint = nil
		turnEnds = true
	case AffiliationBystander:
		turnEnds = true
	}

	// Check for victory when an agent is revealed.
	if next.Winner == nil {
		if next.RedRemaining == 0 {
			winner := TeamRed
			next.Winner = &winner
			next.Phase = PhaseComplete
			next.Hint = nil
		}
		if next.BlueRemaining == 0 {
			winner := TeamBlue
			next.Winner = &winner
			next.Phase = PhaseComplete
			next.Hint = nil
		}
	}

	if next.Winner == nil {
		if card.Affiliation == AffiliationBystander || card.Affiliation == AffiliationAssassin {
			turnEnds = true
		} else if card.Affiliation == AffiliationRedAgent || card.Affiliation == AffiliationBlueAgent {
			if hint.RemainingGuesses == 0 {
				turnEnds = true
			}
			if card.Affiliation == AffiliationRedAgent && participant.Team != TeamRed {
				turnEnds = true
			}
			if card.Affiliation == AffiliationBlueAgent && participant.Team != TeamBlue {
				turnEnds = true
			}
		}

		if turnEnds {
			next.Phase = PhaseWaitingForHint
			next.CurrentTurn = state.CurrentTurn.Opponent()
			next.Hint = nil
		}
	}

	next.Version++
	next.UpdatedAt = now

	return next, GuessOutcome{CardRevealed: card, TurnEnded: turnEnds}, nil
}

// ApplyEndTurn allows operators to stop guessing voluntarily.
func ApplyEndTurn(state GameState, actorID string, now time.Time) (GameState, error) {
	if state.Phase != PhaseWaitingForGuess {
		return state, NewRuleError("invalid_phase", "cannot end turn right now")
	}
	if state.Winner != nil {
		return state, NewRuleError("game_complete", "game already finished")
	}

	participant, ok := state.Participants[actorID]
	if !ok {
		return state, NewRuleError("participant_not_found", "participant must join before acting")
	}
	if participant.Role != RoleOperator {
		return state, NewRuleError("role_violation", "only operators can end the turn")
	}
	if participant.Team != state.CurrentTurn {
		return state, NewRuleError("wrong_team", "only active team can end the turn")
	}

	next := state.Clone()
	next.Phase = PhaseWaitingForHint
	next.CurrentTurn = participant.Team.Opponent()
	next.Hint = nil
	next.Version++
	next.UpdatedAt = now

	return next, nil
}
