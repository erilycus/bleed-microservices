package repository

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/model"
	"github.com/oklog/ulid/v2"
)

type LobbyRepository interface {
	CreateLobby(ctx context.Context, lobby *model.Lobby) (*model.Lobby, error)
	UpdateLobby(ctx context.Context, lobby *model.Lobby) (*model.Lobby, error)
	DeleteLobbyByID(ctx context.Context, lobbyID ulid.ULID) error

	GetLobbyById(ctx context.Context, lobbyID ulid.ULID) (*model.Lobby, error)
	GetLobbyWithPlayers(ctx context.Context, lobbyID string) (*model.Lobby, []string, error)
	GetPlayersInLobby(ctx context.Context, lobbyID string) ([]string, error)
}
