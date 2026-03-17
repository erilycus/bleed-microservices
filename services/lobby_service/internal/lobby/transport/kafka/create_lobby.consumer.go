package kafka

import (
	"context"
	"time"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/commands"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	pb "bitbucket.org/assguard-securities/bleed-microservices/shared/proto/lobby"
	"github.com/avast/retry-go"
	"github.com/oklog/ulid/v2"
	"github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

const (
	retryAttempts = 3
	retryDelay    = 300 * time.Millisecond
)

var (
	retryOptions = []retry.Option{retry.Attempts(retryAttempts), retry.Delay(retryDelay), retry.DelayType(retry.BackOffDelay)}
)

// processCreateLobby processes the creation of a lobby and handles retries for producing the event to Kafka.
func (s *lobbyRecordProcessor) processCreateLobby(ctx context.Context, r *kafka.Reader, m kafka.Message) {
	s.metrics.HostLobbyKafkaMessages.Add(ctx, 1)

	ctx, span := observability.StartKafkaConsumerTracerSpan(ctx, m.Headers, s.cfg.Service.Name, "lobbyMessageProcessor.processCreateLobby")
	defer span.End()

	var msg pb.CreateLobbyRequest
	if err := proto.Unmarshal(m.Value, &msg); err != nil {
		s.log.WarnMsg("proto.Unmarshal", err)
		s.commitErrMessage(ctx, r, m)
		return
	}

	lobbyID, err := ulid.Parse(msg.GetLobbyId())
	if err != nil {
		s.log.WarnMsg("proto.Unmarshal", err)
		s.commitErrMessage(ctx, r, m)
		return
	}

	hostID, ok := ctx.Value("account_id").(ulid.ULID)
	if !ok {
		s.log.Warn("failed to get account_id from context")
		s.commitErrMessage(ctx, r, m)
		return
	}

	command := commands.NewCreateLobbyCommand(lobbyID, hostID, msg.GetLobbyCapacity(), msg.GetLobbyDuration())
	if err := s.v.StructCtx(ctx, command); err != nil {
		s.log.WarnMsg("validate", err)
		s.commitErrMessage(ctx, r, m)
		return
	}

	if err := retry.Do(func() error {
		return s.ps.Commands.CreateLobby.Handle(ctx, command)
	}, append(retryOptions, retry.Context(ctx))...); err != nil {
		s.log.WarnMsg("CreateProduct.Handle", err)
		s.metrics.ErrorKafkaMessages.Add(ctx, 1)
		return
	}
}
