package mappers

import (
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/model"
	lobbyProto "bitbucket.org/assguard-securities/bleed-microservices/shared/proto/lobby"
	"github.com/oklog/ulid/v2"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func LobbyToGrpcMessage(lobby *model.Lobby) *lobbyProto.Lobby {
	return &lobbyProto.Lobby{
		LobbyId:       lobby.LobbyID.String(),
		LobbyCapacity: uint32(lobby.LobbyCapacity),
		LobbyDuration: uint32(lobby.LobbyDuration),
		LobbyHost:     lobby.LobbyHost.String(),
		// LobbyPlayers:  lobby.LobbyPlayers,
		CreatedAt: timestamppb.New(lobby.CreatedAt),
		UpdatedAt: timestamppb.New(lobby.UpdatedAt),
	}
}

func LobbyFromGrpcMessage(lobby *lobbyProto.Lobby) (*model.Lobby, error) {

	lobbyID, err := ulid.Parse(lobby.GetLobbyId())
	if err != nil {
		return nil, err
	}
	hostID, err := ulid.Parse(lobby.GetLobbyHost())
	if err != nil {
		return nil, err
	}

	return &model.Lobby{
		LobbyID:       lobbyID,
		LobbyCapacity: lobby.GetLobbyCapacity(),
		LobbyDuration: lobby.GetLobbyDuration(),
		LobbyHost:     hostID,
		// LobbyPlayers:  lobby.GetLobbyPlayers(),
		CreatedAt: lobby.GetCreatedAt().AsTime(),
		UpdatedAt: lobby.GetUpdatedAt().AsTime(),
	}, nil
}

func LobbyToGrpc(lobby *model.Lobby) *lobbyProto.Lobby {
	return &lobbyProto.Lobby{
		LobbyId:       lobby.LobbyID.String(),
		LobbyCapacity: uint32(lobby.LobbyCapacity),
		LobbyDuration: uint32(lobby.LobbyDuration),
		LobbyHost:     lobby.LobbyHost.String(),
		// LobbyPlayers:  lobby.LobbyPlayers,
		CreatedAt: timestamppb.New(lobby.CreatedAt),
		UpdatedAt: timestamppb.New(lobby.UpdatedAt),
	}
}
