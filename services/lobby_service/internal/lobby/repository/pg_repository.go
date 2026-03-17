package repository

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/model"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oklog/ulid/v2"
	"github.com/pkg/errors"
)

type lobbyRepository struct {
	log logger.Logger
	cfg *config.Config
	db  *pgxpool.Pool
}

func NewLobbyRepository(logger logger.Logger, config *config.Config, db *pgxpool.Pool) LobbyRepository {
	return &lobbyRepository{
		log: logger,
		cfg: config,
		db:  db,
	}
}

func (l *lobbyRepository) CreateLobby(ctx context.Context, lobby *model.Lobby) (*model.Lobby, error) {
	// span, ctx := opentracing.StartSpanFromContext(ctx, "lobbyRepository.CreateLobby")
	// defer span.Finish()

	var created model.Lobby
	if err := l.db.QueryRow(ctx, createLobbyQuery, lobby.LobbyID, lobby.LobbyCapacity, lobby.LobbyDuration, lobby.LobbyHost).Scan(
		&created.LobbyID,
		&created.LobbyCapacity,
		&created.LobbyDuration,
		&created.LobbyHost,
		&created.CreatedAt,
		&created.UpdatedAt,
	); err != nil {
		return nil, errors.Wrap(err, "db.QueryRow")
	}

	return &created, nil
}

func (l *lobbyRepository) UpdateLobby(ctx context.Context, lobby *model.Lobby) (*model.Lobby, error) {
	// span, ctx := opentracing.StartSpanFromContext(ctx, "lobbyRepository.UpdateProduct")
	// defer span.Finish()

	var updated model.Lobby
	if err := l.db.QueryRow(ctx, updateLobbyQuery, lobby.LobbyCapacity, lobby.LobbyDuration, lobby.LobbyHost, lobby.LobbyID).Scan(
		&updated.LobbyID,
		&updated.LobbyCapacity,
		&updated.LobbyDuration,
		&updated.LobbyHost,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	); err != nil {
		return nil, errors.Wrap(err, "db.QueryRow")
	}

	return &updated, nil
}

func (l *lobbyRepository) GetLobbyById(ctx context.Context, lobbyID ulid.ULID) (*model.Lobby, error) {
	// span, ctx := opentracing.StartSpanFromContext(ctx, "lobbyRepository.GetProductById")
	// defer span.Finish()

	var lobby model.Lobby
	if err := l.db.QueryRow(ctx, getLobbyByIdQuery, lobbyID).Scan(
		&lobby.LobbyID,
		&lobby.LobbyCapacity,
		&lobby.LobbyDuration,
		&lobby.LobbyHost,
		&lobby.CreatedAt,
		&lobby.UpdatedAt,
	); err != nil {
		return nil, errors.Wrap(err, "db.QueryRow")
	}

	return &lobby, nil
}

func (p *lobbyRepository) DeleteLobbyByID(ctx context.Context, lobbyID ulid.ULID) error {
	// span, ctx := opentracing.StartSpanFromContext(ctx, "lobbyRepository.DeleteProductByID")
	// defer span.Finish()

	_, err := p.db.Exec(ctx, deleteLobbyByIdQuery, lobbyID)
	if err != nil {
		return errors.Wrap(err, "Exec")
	}

	return nil
}

func (l *lobbyRepository) GetPlayersInLobby(ctx context.Context, lobbyID string) ([]string, error) {
	// span, ctx := opentracing.StartSpanFromContext(ctx, "lobbyRepository.GetPlayersInLobby")
	// defer span.Finish()

	rows, err := l.db.Query(ctx, getPlayersInLobbyQuery, lobbyID)
	if err != nil {
		return nil, errors.Wrap(err, "db.Query")
	}
	defer rows.Close()

	var playerIDs []string
	for rows.Next() {
		var playerID string
		if err := rows.Scan(&playerID); err != nil {
			return nil, errors.Wrap(err, "rows.Scan")
		}
		playerIDs = append(playerIDs, playerID)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "rows.Err")
	}

	return playerIDs, nil
}

func (l *lobbyRepository) GetLobbyWithPlayers(ctx context.Context, lobbyID string) (*model.Lobby, []string, error) {
	// span, ctx := opentracing.StartSpanFromContext(ctx, "lobbyRepository.GetLobbyWithPlayers")
	// defer span.Finish()

	var lobby model.Lobby
	var playerIDs []string

	err := l.db.QueryRow(ctx, getLobbyWithPlayersQuery, lobbyID).Scan(
		&lobby.LobbyID,
		&lobby.LobbyCapacity,
		&lobby.LobbyDuration,
		&lobby.LobbyHost,
		&lobby.CreatedAt,
		&lobby.UpdatedAt,
		&playerIDs,
	)

	if err != nil {
		return nil, nil, errors.Wrap(err, "db.QueryRow")
	}

	return &lobby, playerIDs, nil
}
