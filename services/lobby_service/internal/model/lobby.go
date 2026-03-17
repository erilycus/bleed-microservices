package model

import (
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/syndtr/goleveldb/leveldb/errors"
)

var (
	MinLobbyCapacity uint32 = 2
	MaxLobbyCapacity uint32 = 10
	MinLobbyDuration uint32 = 5
	MaxLobbyDuration uint32 = 60
)

var (
	ErrInvalidLobbyCapacity = errors.New("invalid lobby capacity")
	ErrInvalidLobbyDuration = errors.New("invalid lobby duration")
	ErrInvalidLobbyHost     = errors.New("invalid lobby host")
	ErrInvalidId            = errors.New("invalid lobby ID")
	ErrGeneratingLobbyID    = errors.New("error generating lobby ID")
)

type Lobby struct {
	LobbyID       ulid.ULID   `json:"lobby_id"`
	LobbyCapacity uint32      `json:"lobby_capacity"`
	LobbyDuration uint32      `json:"lobby_duration"`
	LobbyHost     ulid.ULID   `json:"lobby_host"`
	LobbyPlayers  []ulid.ULID `json:"lobby_players"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

func NewLobby(id *ulid.ULID, host *ulid.ULID, capacity uint32, duartion uint32) (*Lobby, error) {
	// Validate the lobby size
	if capacity < MinLobbyCapacity || capacity > MaxLobbyCapacity {
		return nil, ErrInvalidLobbyCapacity
	}
	// Validate the lobby Duration
	if duartion < MinLobbyCapacity || duartion > MaxLobbyDuration {
		return nil, ErrInvalidLobbyDuration
	}
	// Validate the lobby host
	var HostId ulid.ULID
	if host == nil {
		return nil, ErrInvalidLobbyHost
	}
	// Validate the lobby ID
	var LobbyId ulid.ULID
	if id == nil {
		var err error
		LobbyId, err = ulid.New(ulid.Now(), nil)
		if err != nil {
			return nil, ErrGeneratingLobbyID
		}
	} else {
		LobbyId = *id
	}

	return &Lobby{
		LobbyID:       LobbyId,
		LobbyCapacity: capacity,
		LobbyDuration: duartion,
		LobbyHost:     HostId,
		LobbyPlayers: []ulid.ULID{
			HostId, // Add the host to the players list
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (l *Lobby) ID() ulid.ULID {
	return l.LobbyID
}

// func (l *Lobby) AddPlayer(playerID ID) error {
// 	// Validate Player ID
// 	if !utils.ValidID(utils.ID(playerID)) {
// 		return ErrInvalidID
// 	}
// 	// Check Lobby size
// 	if len(l.Players) >= int(l.Size) {
// 		return ErrLobbyFull
// 	}
// 	// Check if the player is already in the lobby
// 	for _, player := range l.Players {
// 		if player == ID(playerID) {
// 			return ErrPlayerAlreadyInLobby
// 		}
// 	}
// 	// Add the player to the lobby
// 	l.Players = append(l.Players, ID(playerID))
// 	// Update the lobby's updated timestamp
// 	l.UpdatedAt = time.Now().UTC()

// 	return nil
// }

// // Remove a player from the lobby
// func (l *Lobby) RemovePlayer(playerID ID) error {
// 	// Validate Player ID
// 	if !utils.ValidID(utils.ID(playerID)) {
// 		return ErrInvalidID
// 	}
// 	// Check if the player is in the lobby
// 	for i, player := range l.Players {
// 		if player == ID(playerID) {
// 			l.Players = append(l.Players[:i], l.Players[i+1:]...)
// 			l.UpdatedAt = time.Now().UTC()
// 			return nil
// 		}
// 	}

// 	return ErrPlayerNotInLobby
// }

// // IsFull checks if the lobby is full
// func (l *Lobby) IsFull() bool {
// 	return len(l.Players) >= int(l.Size)
// }

// func (l *Lobby) GetTTL() LobbyTTL {
// 	return l.TTL
// }

// func (l *Lobby) GetPlayers() []ID {
// 	return l.Players
// }
