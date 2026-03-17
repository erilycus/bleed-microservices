package queries

import (
	"github.com/oklog/ulid/v2"
)

type LobbyQueries struct {
	GetLobbyById GetLobbyByIdHandler
}

func NewLobbyQueries(getLobbyById GetLobbyByIdHandler) *LobbyQueries {
	return &LobbyQueries{GetLobbyById: getLobbyById}
}

type GetLobbyByIdQuery struct {
	LobbyID ulid.ULID `json:"lobbyId" validate:"required,gte=0,lte=255"`
}

func NewGetLobbyByIdQuery(lobbyID ulid.ULID) *GetLobbyByIdQuery {
	return &GetLobbyByIdQuery{LobbyID: lobbyID}
}
