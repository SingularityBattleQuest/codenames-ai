package game

import (
	"fmt"
	"math/rand"
	"time"
)

// BoardWordCount defines how many words are used per board.
const BoardWordCount = 25

// GenerateBoard deterministically creates a board using the supplied seed and word list.
func GenerateBoard(seed int64, candidates []string) ([]Card, Team, error) {
	if len(candidates) < BoardWordCount {
		return nil, "", fmt.Errorf("game: need at least %d words, got %d", BoardWordCount, len(candidates))
	}

	rng := rand.New(rand.NewSource(seed))

	indices := rng.Perm(len(candidates))[:BoardWordCount]
	words := make([]string, BoardWordCount)
	for i, idx := range indices {
		words[i] = candidates[idx]
	}

	startingTeam := TeamRed
	if rng.Intn(2) == 0 {
		startingTeam = TeamBlue
	}

	affiliations := buildAffiliations(startingTeam)
	rng.Shuffle(len(affiliations), func(i, j int) {
		affiliations[i], affiliations[j] = affiliations[j], affiliations[i]
	})

	cards := make([]Card, BoardWordCount)
	for i := 0; i < BoardWordCount; i++ {
		cards[i] = Card{Word: words[i], Affiliation: affiliations[i]}
	}

	return cards, startingTeam, nil
}

func buildAffiliations(starting Team) []CardAffiliation {
	affiliations := make([]CardAffiliation, 0, BoardWordCount)

	var startAff, otherAff CardAffiliation
	if starting == TeamRed {
		startAff = AffiliationRedAgent
		otherAff = AffiliationBlueAgent
	} else {
		startAff = AffiliationBlueAgent
		otherAff = AffiliationRedAgent
	}

	for i := 0; i < 9; i++ {
		affiliations = append(affiliations, startAff)
	}
	for i := 0; i < 8; i++ {
		affiliations = append(affiliations, otherAff)
	}
	for i := 0; i < 7; i++ {
		affiliations = append(affiliations, AffiliationBystander)
	}
	affiliations = append(affiliations, AffiliationAssassin)

	return affiliations
}

// SeedFromTime returns a seed derived from the current time in UTC.
func SeedFromTime(now time.Time) int64 {
	return now.UTC().UnixNano()
}
