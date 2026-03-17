package commands

import (
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/repository"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/oklog/ulid/v2"
)

type LeaveLobbyCmdHandler interface {
	Handle(cmd *LeaveLobbyCommand) error
}

type leaveLobbyHandler struct {
	log       logger.Logger
	cfg       *config.Config
	repo      repository.LobbyRepository
	publisher kafka.Publisher
}

func NewLeaveLobbyCommand(lobbyID ulid.ULID) *LeaveLobbyCommand {
	return &LeaveLobbyCommand{
		LobbyID: lobbyID,
	}
}

func NewLeaveLobbyHandler(logger logger.Logger, cfg *config.Config, repo repository.LobbyRepository, publisher kafka.Publisher) *leaveLobbyHandler {
	return &leaveLobbyHandler{
		log:       logger,
		cfg:       cfg,
		repo:      repo,
		publisher: publisher,
	}
}

func (h *leaveLobbyHandler) Handle(cmd *LeaveLobbyCommand) error {
	return nil
}
