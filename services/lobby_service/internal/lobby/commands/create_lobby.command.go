package commands

import (
	"context"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/repository"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/model"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/mappers"
	kafkaClient "bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	pb "bitbucket.org/assguard-securities/bleed-microservices/shared/proto/lobby"
	"google.golang.org/protobuf/proto"
)

type CreateLobbyCommand struct {
	LobbyId       ulid.ULID `json:"lobby_id"`
	HostId        ulid.ULID `json:"host_id"`
	LobbyCapacity uint32    `json:"lobby_capacity" validate:"required"`
	LobbyDuration uint32    `json:"lobby_duration" validate:"required"`
}

type CreateLobbyCmdHandler interface {
	Handle(ctx context.Context, command *CreateLobbyCommand) error
}

type createLobbyHandler struct {
	log       logger.Logger
	cfg       *config.Config
	repo      repository.LobbyRepository
	publisher kafkaClient.Publisher
}

func NewCreateLobbyCommand(lobbyId ulid.ULID, hostId ulid.ULID, lobbyCapacity uint32, lobbyDuration uint32) *CreateLobbyCommand {
	return &CreateLobbyCommand{
		LobbyId:       lobbyId,
		HostId:        hostId,
		LobbyCapacity: lobbyCapacity,
		LobbyDuration: lobbyDuration,
	}
}

func NewCreateLobbyHandler(log logger.Logger, cfg *config.Config, repo repository.LobbyRepository, publisher kafkaClient.Publisher) *createLobbyHandler {
	return &createLobbyHandler{
		log:       log,
		cfg:       cfg,
		repo:      repo,
		publisher: publisher,
	}
}

func (c *createLobbyHandler) Handle(ctx context.Context, command *CreateLobbyCommand) error {
	ctx, span := observability.StartHandlerTracerSpan(ctx, c.cfg.Service.Name, "createLobbyHandler.Handle")
	defer span.End()

	hostID, ok := ctx.Value("account_id").(ulid.ULID)
	if !ok {
		return errors.New("account_id not found in context")
	}

	lobbyDto, err := model.NewLobby(
		(*ulid.ULID)(&command.LobbyId),
		(*ulid.ULID)(&hostID),
		command.LobbyCapacity,
		command.LobbyDuration,
	)
	if err != nil {
		return errors.Wrap(err, "failed to create lobby object")
	}

	lobby, err := c.repo.CreateLobby(ctx, lobbyDto)
	if err != nil {
		return err
	}

	event := &pb.LobbyCreatedEvent{
		Lobby: mappers.LobbyToGrpcMessage(lobby),
	}
	recBytes, err := proto.Marshal(event)
	if err != nil {
		return errors.Wrap(err, "failed to marshal CreateLobbyRequest")
	}
	message := kafka.Message{
		Topic:   c.cfg.PubSub.Topics.LobbyCreated.TopicName,
		Value:   recBytes,
		Time:    time.Now().UTC(),
		Headers: observability.GetKafkaTracingHeadersFromCtx(ctx),
	}

	return c.publisher.Publish(ctx, message)
}
