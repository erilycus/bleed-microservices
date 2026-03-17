package queries

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/repository"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/model"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
)

type GetLobbyByIdHandler interface {
	Handle(ctx context.Context, query *GetLobbyByIdQuery) (*model.Lobby, error)
}

type getLobbyByIdHandler struct {
	log  logger.Logger
	cfg  *config.Config
	repo repository.LobbyRepository
}

func NewGetLobbyByIdHandler(log logger.Logger, cfg *config.Config, repo repository.LobbyRepository) *getLobbyByIdHandler {
	return &getLobbyByIdHandler{log: log, cfg: cfg, repo: repo}
}

func (q *getLobbyByIdHandler) Handle(ctx context.Context, query *GetLobbyByIdQuery) (*model.Lobby, error) {
	return q.repo.GetLobbyById(ctx, query.LobbyID)
}
