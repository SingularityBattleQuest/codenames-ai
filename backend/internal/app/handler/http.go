package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"backend/internal/app/service"
	"backend/internal/domain/game"

	"github.com/aws/aws-lambda-go/events"
)

// APIGatewayHandler adapts the GameService for API Gateway proxy events.
type APIGatewayHandler struct {
	service *service.GameService
}

// NewAPIGatewayHandler constructs a handler.
func NewAPIGatewayHandler(svc *service.GameService) *APIGatewayHandler {
	return &APIGatewayHandler{service: svc}
}

// Handle routes API Gateway proxy requests to domain actions.
func (h *APIGatewayHandler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if req.HTTPMethod == http.MethodOptions {
		return respondNoContent(), nil
	}

	path := strings.Trim(req.Path, "/")
	parts := strings.Split(path, "/")

	switch req.HTTPMethod {
	case http.MethodPost:
		if len(parts) == 1 && parts[0] == "rooms" {
			return h.handleCreateRoom(ctx, req)
		}
		if len(parts) >= 3 && parts[0] == "rooms" {
			roomID := parts[1]
			action := parts[2]
			switch action {
			case "participants":
				return h.handleJoinRoom(ctx, roomID, req)
			case "hint":
				return h.handleSubmitHint(ctx, roomID, req)
			case "guess":
				return h.handleSubmitGuess(ctx, roomID, req)
			case "end-turn":
				return h.handleEndTurn(ctx, roomID, req)
			}
		}
	case http.MethodGet:
		if len(parts) == 2 && parts[0] == "rooms" {
			return h.handleGetRoom(ctx, parts[1], req)
		}
	}

	return respondError(http.StatusNotFound, "not_found", "resource not found"), nil
}

func (h *APIGatewayHandler) handleCreateRoom(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body struct {
		RoomID string `json:"roomId"`
		Seed   *int64 `json:"seed"`
	}
	if err := decodeBody(req.Body, &body); err != nil {
		return respondError(http.StatusBadRequest, "bad_request", err.Error()), nil
	}

	state, err := h.service.CreateRoom(ctx, service.CreateRoomInput{RoomID: body.RoomID, Seed: body.Seed})
	if err != nil {
		return mapError(err), nil
	}

	return respondJSON(http.StatusCreated, map[string]any{"state": state}), nil
}

func (h *APIGatewayHandler) handleGetRoom(ctx context.Context, roomID string, _ events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	state, err := h.service.GetRoom(ctx, roomID)
	if err != nil {
		return mapError(err), nil
	}
	return respondJSON(http.StatusOK, map[string]any{"state": state}), nil
}

func (h *APIGatewayHandler) handleJoinRoom(ctx context.Context, roomID string, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body struct {
		ID   string               `json:"id"`
		Name string               `json:"name"`
		Team game.Team            `json:"team"`
		Role game.ParticipantRole `json:"role"`
	}
	if err := decodeBody(req.Body, &body); err != nil {
		return respondError(http.StatusBadRequest, "bad_request", err.Error()), nil
	}

	state, err := h.service.JoinRoom(ctx, service.JoinRoomInput{
		RoomID: roomID,
		Participant: game.Participant{
			ID:   body.ID,
			Name: strings.TrimSpace(body.Name),
			Team: body.Team,
			Role: body.Role,
		},
	})
	if err != nil {
		return mapError(err), nil
	}

	return respondJSON(http.StatusOK, map[string]any{"state": state}), nil
}

func (h *APIGatewayHandler) handleSubmitHint(ctx context.Context, roomID string, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body struct {
		Actor string `json:"actorId"`
		Word  string `json:"word"`
		Count int    `json:"count"`
	}
	if err := decodeBody(req.Body, &body); err != nil {
		return respondError(http.StatusBadRequest, "bad_request", err.Error()), nil
	}

	state, err := h.service.SubmitHint(ctx, service.SubmitHintInput{
		RoomID: roomID,
		Actor:  body.Actor,
		Word:   body.Word,
		Count:  body.Count,
	})
	if err != nil {
		return mapError(err), nil
	}

	return respondJSON(http.StatusOK, map[string]any{"state": state}), nil
}

func (h *APIGatewayHandler) handleSubmitGuess(ctx context.Context, roomID string, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body struct {
		Actor string `json:"actorId"`
		Word  string `json:"word"`
	}
	if err := decodeBody(req.Body, &body); err != nil {
		return respondError(http.StatusBadRequest, "bad_request", err.Error()), nil
	}

	result, err := h.service.SubmitGuess(ctx, service.SubmitGuessInput{
		RoomID: roomID,
		Actor:  body.Actor,
		Word:   body.Word,
	})
	if err != nil {
		return mapError(err), nil
	}

	return respondJSON(http.StatusOK, map[string]any{
		"state":   result.State,
		"outcome": result.Outcome,
	}), nil
}

func (h *APIGatewayHandler) handleEndTurn(ctx context.Context, roomID string, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body struct {
		Actor string `json:"actorId"`
	}
	if err := decodeBody(req.Body, &body); err != nil {
		return respondError(http.StatusBadRequest, "bad_request", err.Error()), nil
	}

	state, err := h.service.EndTurn(ctx, service.EndTurnInput{
		RoomID: roomID,
		Actor:  body.Actor,
	})
	if err != nil {
		return mapError(err), nil
	}

	return respondJSON(http.StatusOK, map[string]any{"state": state}), nil
}

func decodeBody(body string, target any) error {
	if strings.TrimSpace(body) == "" {
		body = "{}"
	}
	if err := json.Unmarshal([]byte(body), target); err != nil {
		return fmt.Errorf("invalid json body: %w", err)
	}
	return nil
}

func mapError(err error) events.APIGatewayProxyResponse {
	switch {
	case service.IsNotFound(err):
		return respondError(http.StatusNotFound, "not_found", err.Error())
	case service.IsVersionConflict(err):
		return respondError(http.StatusConflict, "version_conflict", err.Error())
	case game.IsRuleError(err):
		return respondError(http.StatusBadRequest, "rule_violation", err.Error())
	default:
		return respondError(http.StatusInternalServerError, "internal_error", err.Error())
	}
}

func respondJSON(status int, payload any) events.APIGatewayProxyResponse {
	bytes, _ := json.Marshal(payload)
	headers := corsHeaders()
	headers["Content-Type"] = "application/json"
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    headers,
		Body:       string(bytes),
	}
}

func respondError(status int, code, message string) events.APIGatewayProxyResponse {
	return respondJSON(status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func respondNoContent() events.APIGatewayProxyResponse {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusNoContent,
		Headers:    corsHeaders(),
	}
}

func corsHeaders() map[string]string {
	return map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Headers": "Content-Type",
		"Access-Control-Allow-Methods": "GET,POST,OPTIONS",
	}
}
