package repository

const (
	createLobbyQuery = `
			INSERT INTO lobbies (lobby_id, lobby_capacity, lobby_duration, lobby_host, created_at, updated_at)
			VALUES ($1, $2, $3, $4, NOW(), NOW())
			RETURNING lobby_id, lobby_capacity, lobby_duration, lobby_host, created_at, updated_at
	`

	updateLobbyQuery = `
			UPDATE lobbies
			SET
					lobby_capacity = COALESCE(NULLIF($1, 0), lobby_capacity),
					lobby_duration = COALESCE(NULLIF($2, 0), lobby_duration),
					lobby_host = COALESCE(NULLIF($3, '00000000-0000-0000-0000-000000000000'::UUID), lobby_host),
					updated_at = NOW()
			WHERE lobby_id = $4
			RETURNING lobby_id, lobby_capacity, lobby_duration, lobby_host, created_at, updated_at
	`

	getLobbyByIdQuery = `
			SELECT lobby_id, lobby_capacity, lobby_duration, lobby_host, created_at, updated_at
			FROM lobbies
			WHERE lobby_id = $1
	`

	deleteLobbyByIdQuery = `
			DELETE FROM lobbies
			WHERE lobby_id = $1
	`

	addPlayerToLobbyQuery = `
			INSERT INTO lobby_players (lobby_id, player_id)
			VALUES ($1, $2)
	`

	removePlayerFromLobbyQuery = `
			DELETE FROM lobby_players
			WHERE lobby_id = $1 AND player_id = $2
	`

	getPlayersInLobbyQuery = `
			SELECT player_id
			FROM lobby_players
			WHERE lobby_id = $1
	`

	getLobbyWithPlayersQuery = `
			SELECT l.lobby_id, l.lobby_capacity, l.lobby_duration, l.lobby_host, l.created_at, l.updated_at, array_agg(lp.player_id) as lobby_players
			FROM lobbies l
			LEFT JOIN lobby_players lp ON l.lobby_id = lp.lobby_id
			WHERE l.lobby_id = $1
			GROUP BY l.lobby_id
	`
)
