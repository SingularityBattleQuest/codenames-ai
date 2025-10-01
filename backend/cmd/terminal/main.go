package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"backend/internal/domain/game"
	"backend/internal/domain/words"
)

var defaultParticipants = []game.Participant{
	{ID: "red_spymaster", Name: "Red Spymaster", Team: game.TeamRed, Role: game.RoleSpymaster},
	{ID: "red_operator", Name: "Red Operators", Team: game.TeamRed, Role: game.RoleOperator},
	{ID: "blue_spymaster", Name: "Blue Spymaster", Team: game.TeamBlue, Role: game.RoleSpymaster},
	{ID: "blue_operator", Name: "Blue Operators", Team: game.TeamBlue, Role: game.RoleOperator},
}

var errQuit = errors.New("quit requested")

func main() {
	seedFlag := flag.Int64("seed", 0, "seed for deterministic board (0 uses current time)")
	roomFlag := flag.String("room", "terminal", "room identifier label")
	flag.Parse()

	seed := *seedFlag
	if seed == 0 {
		seed = game.SeedFromTime(time.Now().UTC())
	}

	if err := run(*roomFlag, seed); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(roomID string, seed int64) error {
	start := time.Now().UTC()
	state, err := game.NewGameState(roomID, seed, words.Copy(), start)
	if err != nil {
		return err
	}

	state, err = assignDefaultParticipants(state, start)
	if err != nil {
		return err
	}

	fmt.Printf("Terminal Codenames — room %s (seed %d)\n", roomID, seed)
	fmt.Println("Type 'help' to list available commands. Use 'spymaster' to reveal affiliations.")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024), 64*1024)

	for {
		if state.Winner != nil {
			fmt.Printf("\nGame over! %s team wins.\n", formatTeam(*state.Winner))
			renderBoard(state, true)
			return nil
		}

		printTurnSummary(state)
		fmt.Print("› ")

		if !scanner.Scan() {
			fmt.Println()
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if err := handleCommand(&state, input); err != nil {
			if errors.Is(err, errQuit) {
				fmt.Println("Thanks for playing!")
				return nil
			}
			fmt.Printf("! %s\n", describeError(err))
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	fmt.Println("Input closed. Goodbye!")
	return nil
}

func assignDefaultParticipants(state game.GameState, now time.Time) (game.GameState, error) {
	next := state
	var err error
	for _, participant := range defaultParticipants {
		next, err = game.AssignParticipant(next, participant, now)
		if err != nil {
			return state, err
		}
	}
	return next, nil
}

func handleCommand(state *game.GameState, input string) error {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil
	}

	switch strings.ToLower(fields[0]) {
	case "help", "?":
		printHelp()
		return nil
	case "board":
		renderBoard(*state, false)
		return nil
	case "spymaster", "spy", "reveal":
		renderBoard(*state, true)
		return nil
	case "status":
		printFullStatus(*state)
		return nil
	case "hint":
		if len(fields) < 3 {
			return fmt.Errorf("usage: hint <word> <count>")
		}
		count, err := strconv.Atoi(fields[len(fields)-1])
		if err != nil {
			return fmt.Errorf("invalid count: %w", err)
		}
		word := strings.Join(fields[1:len(fields)-1], " ")
		return applyHint(state, word, count)
	case "guess":
		if len(fields) < 2 {
			return fmt.Errorf("usage: guess <word>")
		}
		word := strings.Join(fields[1:], " ")
		return applyGuess(state, word)
	case "end", "pass":
		return endTurn(state)
	case "quit", "exit":
		return errQuit
	default:
		return fmt.Errorf("unknown command: %s (type 'help' for options)", fields[0])
	}
}

func applyHint(state *game.GameState, word string, count int) error {
	actorID := participantID(state.CurrentTurn, game.RoleSpymaster)
	if actorID == "" {
		return fmt.Errorf("no spymaster registered for %s", formatTeam(state.CurrentTurn))
	}

	next, err := game.ApplyHint(*state, actorID, word, count, time.Now().UTC())
	if err != nil {
		return err
	}

	*state = next
	fmt.Printf("Submitted hint: %s (%d)\n", strings.ToUpper(strings.TrimSpace(word)), count)
	return nil
}

func applyGuess(state *game.GameState, word string) error {
	actorID := participantID(state.CurrentTurn, game.RoleOperator)
	if actorID == "" {
		return fmt.Errorf("no operator registered for %s", formatTeam(state.CurrentTurn))
	}

	next, outcome, err := game.ApplyGuess(*state, actorID, word, time.Now().UTC())
	if err != nil {
		return err
	}

	*state = next

	fmt.Printf("Revealed %s: %s\n", strings.ToUpper(strings.TrimSpace(word)), describeAffiliation(outcome.CardRevealed.Affiliation))
	if outcome.TurnEnded {
		fmt.Printf("Turn ended. Next up: %s team.\n", formatTeam(next.CurrentTurn))
	} else if next.Hint != nil {
		fmt.Printf("Remaining guesses: %d\n", next.Hint.RemainingGuesses)
	}
	return nil
}

func endTurn(state *game.GameState) error {
	actorID := participantID(state.CurrentTurn, game.RoleOperator)
	if actorID == "" {
		return fmt.Errorf("no operator registered for %s", formatTeam(state.CurrentTurn))
	}

	next, err := game.ApplyEndTurn(*state, actorID, time.Now().UTC())
	if err != nil {
		return err
	}

	*state = next
	fmt.Printf("Ended turn. Next up: %s team.\n", formatTeam(next.CurrentTurn))
	return nil
}

func participantID(team game.Team, role game.ParticipantRole) string {
	for _, participant := range defaultParticipants {
		if participant.Team == team && participant.Role == role {
			return participant.ID
		}
	}
	return ""
}

func printTurnSummary(state game.GameState) {
	fmt.Printf("\n--- %s turn | %s ---\n", strings.ToUpper(string(state.CurrentTurn)), strings.ReplaceAll(string(state.Phase), "_", " "))
	fmt.Printf("Red remaining: %d | Blue remaining: %d\n", state.RedRemaining, state.BlueRemaining)
	if state.Hint != nil {
		fmt.Printf("Active hint: %s (%d) | Remaining guesses: %d\n", state.Hint.Word, state.Hint.Count, state.Hint.RemainingGuesses)
	}
}

func printFullStatus(state game.GameState) {
	fmt.Printf("Room: %s | Seed: %d | Version: %d\n", state.RoomID, state.Seed, state.Version)
	fmt.Printf("Phase: %s | Current turn: %s\n", strings.ReplaceAll(string(state.Phase), "_", " "), formatTeam(state.CurrentTurn))
	if state.Winner != nil {
		fmt.Printf("Winner: %s\n", formatTeam(*state.Winner))
	}
	fmt.Printf("Red remaining: %d | Blue remaining: %d\n", state.RedRemaining, state.BlueRemaining)
	if state.Hint != nil {
		fmt.Printf("Hint: %s (%d) | Remaining guesses: %d\n", state.Hint.Word, state.Hint.Count, state.Hint.RemainingGuesses)
	} else {
		fmt.Println("Hint: none")
	}
}

func renderBoard(state game.GameState, reveal bool) {
	title := "Operator Board"
	if reveal {
		title = "Spymaster Board (spoilers)"
	}
	fmt.Printf("\n%s\n%s\n", title, strings.Repeat("-", len(title)))

	for i, card := range state.Board {
		label := formatCard(card, reveal)
		fmt.Printf("%2d %-18s", i+1, label)
		if (i+1)%5 == 0 {
			fmt.Println()
		} else {
			fmt.Print(" | ")
		}
	}
	fmt.Println()
}

func formatCard(card game.Card, reveal bool) string {
	word := card.Word
	if card.Revealed {
		word = strings.ToLower(word)
	} else {
		word = strings.ToUpper(word)
	}

	affix := ""
	if card.Revealed {
		affix = fmt.Sprintf("[%s]", shortAffiliation(card.Affiliation))
	} else if reveal {
		affix = fmt.Sprintf("(%s)", shortAffiliation(card.Affiliation))
	}

	return word + affix
}

func shortAffiliation(aff game.CardAffiliation) string {
	switch aff {
	case game.AffiliationRedAgent:
		return "R"
	case game.AffiliationBlueAgent:
		return "B"
	case game.AffiliationAssassin:
		return "X"
	case game.AffiliationBystander:
		return "N"
	default:
		return "?"
	}
}

func describeAffiliation(aff game.CardAffiliation) string {
	switch aff {
	case game.AffiliationRedAgent:
		return "red agent"
	case game.AffiliationBlueAgent:
		return "blue agent"
	case game.AffiliationAssassin:
		return "assassin"
	case game.AffiliationBystander:
		return "bystander"
	default:
		return string(aff)
	}
}

func formatTeam(team game.Team) string {
	if team == "" {
		return "-"
	}
	s := strings.ToLower(string(team))
	return strings.ToUpper(s[:1]) + s[1:]
}

func describeError(err error) string {
	var ruleErr *game.RuleError
	if errors.As(err, &ruleErr) {
		return ruleErr.Message
	}
	return err.Error()
}

func printHelp() {
	fmt.Println("Commands:")
	fmt.Println("  help            - show this help")
	fmt.Println("  board           - show board with revealed cards only")
	fmt.Println("  spymaster       - show board with affiliations (spoilers)")
	fmt.Println("  hint <word> <n> - submit hint for the active team")
	fmt.Println("  guess <word>    - guess a word for the active team")
	fmt.Println("  end             - end the turn voluntarily")
	fmt.Println("  status          - show detailed game state")
	fmt.Println("  quit            - exit the session")
}
