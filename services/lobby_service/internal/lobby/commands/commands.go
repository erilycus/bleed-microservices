package commands

import "github.com/oklog/ulid/v2"

type LobbyCommands struct {
	CreateLobby CreateLobbyCmdHandler
	JoinLobby   JoinLobbyCmdHandler
	LeaveLobby  LeaveLobbyCmdHandler
}

type LeaveLobbyCommand struct {
	LobbyID ulid.ULID `json:"lobby_id" validate:"required"`
}

func NewLobbyCommands(createLobbyCmdHandler CreateLobbyCmdHandler, joinLobbyCmdHandler JoinLobbyCmdHandler, leaveLobbyCmdHandler LeaveLobbyCmdHandler) *LobbyCommands {
	return &LobbyCommands{
		CreateLobby: createLobbyCmdHandler,
		JoinLobby:   joinLobbyCmdHandler,
		LeaveLobby:  leaveLobbyCmdHandler,
	}
}
