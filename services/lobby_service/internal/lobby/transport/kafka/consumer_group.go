package kafka

import (
	"context"
	"sync"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/service"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/metrics"
	kafkaClient "bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/go-playground/validator"
	"github.com/segmentio/kafka-go"
)

const (
	PoolSize int = 30
)

type lobbyRecordProcessor struct {
	log     logger.Logger
	cfg     *config.Config
	v       *validator.Validate
	ps      *service.LobbyService
	metrics *metrics.LobbyServiceMetrics
}

func NewLobbyProcessor(
	log logger.Logger,
	cfg *config.Config,
	v *validator.Validate,
	ps *service.LobbyService,
	metrics *metrics.LobbyServiceMetrics,
) kafkaClient.MessageProcessor {
	return &lobbyRecordProcessor{
		log:     log,
		cfg:     cfg,
		v:       v,
		ps:      ps,
		metrics: metrics,
	}
}

func (s *lobbyRecordProcessor) ProcessRecord(ctx context.Context, r *kafka.Reader, wg *sync.WaitGroup, workerID int) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return // Exit the loop if the context is done
		default:

		}

		m, err := r.FetchMessage(ctx)
		if err != nil {
			s.log.Warnf("workerID: %v, err: %v", workerID, err)
			continue
		}

		s.logProcessMessage(m, workerID)
		switch m.Topic {
		case s.cfg.PubSub.Topics.LobbyCreate.TopicName:
			s.processCreateLobby(ctx, r, m)
		case s.cfg.PubSub.Topics.LobbyUpdate.TopicName:
			// s.processUpdateProduct(ctx, r, m)
			s.log.DPanic("LobbyUpdate topic is not implemented yet")
		case s.cfg.PubSub.Topics.LobbyDelete.TopicName:
			// s.processDeleteProduct(ctx, r, m)
			s.log.DPanic("LobbyDelete topic is not implemented yet")
		}
	}
}
