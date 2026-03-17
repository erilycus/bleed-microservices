package server

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/repository"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/service"
	kafkaConsumer "bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/transport/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/metrics"
	kafkaClient "bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/core/store"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/interceptors"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	"github.com/go-playground/validator"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

var (
	ProducerLingering = false
)

type server struct {
	log          logger.Logger
	config       *config.Config
	validator    *validator.Validate
	store        *pgxpool.Pool
	service      *service.LobbyService
	kafkaConn    *kafka.Conn
	interceptors interceptors.Manager
	metrics      *metrics.LobbyServiceMetrics
	done         chan struct{}
}

func NewServer(log logger.Logger, cfg *config.Config) *server {
	return &server{
		log:       log,
		config:    cfg,
		validator: validator.New(),
	}
}

func (s *server) Run(ctx context.Context) error {
	s.log.Debugf("Starting %s version %s in %s environment", s.config.Service.Name, s.config.Service.Version, s.config.Service.Environment)
	s.done = make(chan struct{})

	// Add Interceptors
	s.interceptors = interceptors.NewInterceptorManager(s.log)
	s.log.Debug("Interceptors added")

	// Add Metrics
	metrics, err := metrics.NewLobbyServiceMetrics(s.config)
	if err != nil {
		return err
	}
	s.metrics = metrics
	s.log.Debug("Metrics added")

	// Add Database
	pgStore, err := store.NewPostgresStore(s.config.Storage.Database)
	if err != nil {
		return err
	}
	if pgStore == nil {
		s.log.Fatal("Postgres store is nil")
	}
	defer pgStore.Close()
	s.store = pgStore
	s.log.Debugf("Storage connected: %v", pgStore.Stat().TotalConns())

	// Add Kafka
	publisher := kafkaClient.NewPublisher(s.log, s.config.PubSub.Kafka.Brokers)
	defer publisher.Close()

	// Add Repository
	lobbyRepo := repository.NewLobbyRepository(s.log, s.config, nil)
	s.log.Debug("Lobby repository added")

	// Add Service
	s.service = service.NewLobbyService(s.log, s.config, lobbyRepo, publisher)
	s.log.Debug("Lobby service added")

	// Add Processor
	lobbyRecordProcessor := kafkaConsumer.NewLobbyProcessor(s.log, s.config, s.validator, s.service, s.metrics)
	s.log.Debug("Lobby processor added")

	s.log.Debug("Starting Writer Kafka consumers")
	cg := kafkaClient.NewConsumerGroup(s.config.PubSub.Kafka.Brokers, s.config.PubSub.Kafka.GroupID, s.log)
	go cg.ConsumeTopic(ctx, s.consumerTopics(), kafkaConsumer.PoolSize, lobbyRecordProcessor.ProcessRecord)

	// Add GRPC Server
	closeGrpcServer, grpcServer, err := s.newLobbyGrpcServer()
	if err != nil {
		return errors.Wrap(err, "newLobbyGrpcServer")
	}
	defer closeGrpcServer()

	if err := s.connectKafkaBrokers(ctx); err != nil {
		return errors.Wrap(err, "s.connectKafkaBrokers")
	}
	defer s.kafkaConn.Close()

	if s.config.PubSub.Kafka.InitTopics {
		s.initKafkaTopics(ctx)
	}

	// Add Observability
	if s.config.Observability.Enabled {
		res, err := observability.NewResource(ctx, s.config.Service.Name)
		if err != nil {
			s.log.Errorf("failed to initialize resource: %v", err)
		} else {
			_, closer := observability.NewTracer(ctx, s.config.Observability.OTEL, res, s.config.Service.Name)
			defer closer()

			s.runHealthCheck(ctx)
			s.runMetrics(ctx, nil, res)
		}
	}
	s.log.Debug("Observability added")

	// Stop GRPC Server with graceful shutdown
	<-ctx.Done()
	grpcServer.GracefulStop()

	return nil
}

func (s *server) Stop(ctx context.Context) error {
	s.log.Debug("Stopping Lobby microservice")

	var stopErr error

	if s.done != nil {
		close(s.done)
	}

	if s.kafkaConn != nil {
		if err := s.kafkaConn.Close(); err != nil {
			s.log.Errorf("failed to close kafka connection: %v", err)
			stopErr = err
		}
	}

	if s.store != nil {
		s.store.Close()
	}

	s.log.Fatal("Lobby Microservice stopped")

	return stopErr
}
