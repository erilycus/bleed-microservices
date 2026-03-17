package service

import (
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/commands"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/queries"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/repository"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
)

const (
	CREATE_LOBBY = "CreateLobby"
)

type LobbyService struct {
	Commands *commands.LobbyCommands
	Queries  *queries.LobbyQueries
}

func NewLobbyService(logger logger.Logger, config *config.Config, repo repository.LobbyRepository, publisher kafka.Publisher) *LobbyService {

	hostLobbyHandler := commands.NewCreateLobbyHandler(logger, config, repo, publisher)
	joinLobbyHandler := commands.NewJoinLobbyHandler(logger, config, repo, publisher)
	leaveLobbyHandler := commands.NewLeaveLobbyHandler(logger, config, repo, publisher)

	getLobbyByIDHandler := queries.NewGetLobbyByIdHandler(logger, config, repo)

	lobbyCommands := commands.NewLobbyCommands(hostLobbyHandler, joinLobbyHandler, leaveLobbyHandler)
	lobbyQueries := queries.NewLobbyQueries(getLobbyByIDHandler)

	return &LobbyService{
		Commands: lobbyCommands,
		Queries:  lobbyQueries,
	}
}
