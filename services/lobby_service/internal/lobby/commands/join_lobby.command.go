package commands

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/repository"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
)

type JoinLobbyCommand struct {
	LobbyID string `json:"lobby_id" validate:"required"`
	TeamID  string `json:"team_id"`
}

type JoinLobbyCmdHandler interface {
	Handle(ctx context.Context, command *JoinLobbyCommand) error
}

type joinLobbyHandler struct {
	log       logger.Logger
	cfg       *config.Config
	repo      repository.LobbyRepository
	publisher kafka.Publisher
}

func NewJoinLobbyCommand(lobbyID string, teamID string) *JoinLobbyCommand {
	return &JoinLobbyCommand{
		LobbyID: lobbyID,
		TeamID:  teamID,
	}
}

func NewJoinLobbyHandler(logger logger.Logger, cfg *config.Config, repo repository.LobbyRepository, publisher kafka.Publisher) *joinLobbyHandler {
	return &joinLobbyHandler{
		log:       logger,
		cfg:       cfg,
		repo:      repo,
		publisher: publisher,
	}
}

func (c *joinLobbyHandler) Handle(ctx context.Context, command *JoinLobbyCommand) error {
	return nil
}
