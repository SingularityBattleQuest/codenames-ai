package game

import "time"

// Team represents one of the two factions in Codenames.
type Team string

const (
	TeamRed  Team = "red"
	TeamBlue Team = "blue"
)

// Opponent returns the opposing team.
func (t Team) Opponent() Team {
	switch t {
	case TeamRed:
		return TeamBlue
	case TeamBlue:
		return TeamRed
	default:
		return ""
	}
}

// CardAffiliation captures the ownership of a word tile.
type CardAffiliation string

const (
	AffiliationRedAgent  CardAffiliation = "red_agent"
	AffiliationBlueAgent CardAffiliation = "blue_agent"
	AffiliationBystander CardAffiliation = "bystander"
	AffiliationAssassin  CardAffiliation = "assassin"
)

// Card represents a single word tile on the board.
type Card struct {
	Word        string          `json:"word"`
	Affiliation CardAffiliation `json:"affiliation"`
	Revealed    bool            `json:"revealed"`
}

// GamePhase represents the current step in the turn lifecycle.
type GamePhase string

const (
	PhaseWaitingForHint  GamePhase = "waiting_for_hint"
	PhaseWaitingForGuess GamePhase = "waiting_for_guess"
	PhaseComplete        GamePhase = "complete"
)

// Hint represents the active hint during a guess phase.
type Hint struct {
	Word             string    `json:"word"`
	Count            int       `json:"count"`
	RemainingGuesses int       `json:"remainingGuesses"`
	GivenBy          string    `json:"givenBy"`
	GivenAt          time.Time `json:"givenAt"`
}

// ParticipantRole captures whether a player is a spymaster or an operator.
type ParticipantRole string

const (
	RoleSpymaster ParticipantRole = "spymaster"
	RoleOperator  ParticipantRole = "operator"
)

// Participant captures the assignment of a user to a role/team.
type Participant struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Team     Team            `json:"team"`
	Role     ParticipantRole `json:"role"`
	JoinedAt time.Time       `json:"joinedAt"`
}

// GameState is the authoritative representation of a room.
type GameState struct {
	RoomID        string                 `json:"roomId"`
	Seed          int64                  `json:"seed"`
	Board         []Card                 `json:"board"`
	Phase         GamePhase              `json:"phase"`
	CurrentTurn   Team                   `json:"currentTurn"`
	Hint          *Hint                  `json:"hint,omitempty"`
	RedRemaining  int                    `json:"redRemaining"`
	BlueRemaining int                    `json:"blueRemaining"`
	Winner        *Team                  `json:"winner,omitempty"`
	Participants  map[string]Participant `json:"participants"`
	Version       int64                  `json:"version"`
	CreatedAt     time.Time              `json:"createdAt"`
	UpdatedAt     time.Time              `json:"updatedAt"`
}
