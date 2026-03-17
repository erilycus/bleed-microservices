package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/constants"
	kafkaClient "bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	"github.com/heptiolabs/healthcheck"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel/sdk/resource"
)

func (s *server) connectKafkaBrokers(ctx context.Context) error {
	kafkaConn, err := kafkaClient.NewKafkaConn(ctx, s.config.PubSub.Kafka)
	if err != nil {
		return errors.Wrap(err, "kafka.NewKafkaCon")
	}

	s.kafkaConn = kafkaConn

	brokers, err := kafkaConn.Brokers()
	if err != nil {
		return errors.Wrap(err, "kafkaConn.Brokers")
	}

	s.log.Infof("kafka connected to brokers: %+v", brokers)

	return nil
}

func (s *server) initKafkaTopics(ctx context.Context) {

	controller, err := s.kafkaConn.Controller()
	if err != nil {
		s.log.WarnMsg("kafkaConn.Controller", err)
		return
	}

	controllerURI := net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port))
	s.log.Infof("kafka controller uri: %s", controllerURI)

	conn, err := kafka.DialContext(ctx, "tcp", controllerURI)
	if err != nil {
		s.log.WarnMsg("initKafkaTopics.DialContext", err)
		return
	}
	defer conn.Close()

	s.log.Infof("established new kafka controller connection: %s", controllerURI)

	lobbyCreateTopic := kafka.TopicConfig{
		Topic:             s.config.PubSub.Topics.LobbyCreate.TopicName,
		NumPartitions:     s.config.PubSub.Topics.LobbyCreate.Partitions,
		ReplicationFactor: s.config.PubSub.Topics.LobbyCreate.ReplicationFactor,
	}
	lobbyCreatedTopic := kafka.TopicConfig{
		Topic:             s.config.PubSub.Topics.LobbyCreated.TopicName,
		NumPartitions:     s.config.PubSub.Topics.LobbyCreated.Partitions,
		ReplicationFactor: s.config.PubSub.Topics.LobbyCreated.ReplicationFactor,
	}
	lobbyUpdateTopic := kafka.TopicConfig{
		Topic:             s.config.PubSub.Topics.LobbyUpdate.TopicName,
		NumPartitions:     s.config.PubSub.Topics.LobbyUpdate.Partitions,
		ReplicationFactor: s.config.PubSub.Topics.LobbyUpdate.ReplicationFactor,
	}
	lobbyUpdatedTopic := kafka.TopicConfig{
		Topic:             s.config.PubSub.Topics.LobbyUpdated.TopicName,
		NumPartitions:     s.config.PubSub.Topics.LobbyUpdated.Partitions,
		ReplicationFactor: s.config.PubSub.Topics.LobbyUpdated.ReplicationFactor,
	}
	lobbyDeleteTopic := kafka.TopicConfig{
		Topic:             s.config.PubSub.Topics.LobbyDelete.TopicName,
		NumPartitions:     s.config.PubSub.Topics.LobbyDelete.Partitions,
		ReplicationFactor: s.config.PubSub.Topics.LobbyDelete.ReplicationFactor,
	}
	lobbyDeletedTopic := kafka.TopicConfig{
		Topic:             s.config.PubSub.Topics.LobbyDeleted.TopicName,
		NumPartitions:     s.config.PubSub.Topics.LobbyDeleted.Partitions,
		ReplicationFactor: s.config.PubSub.Topics.LobbyDeleted.ReplicationFactor,
	}

	if err := conn.CreateTopics(
		lobbyCreateTopic,
		lobbyCreatedTopic,
		lobbyUpdateTopic,
		lobbyUpdatedTopic,
		lobbyDeleteTopic,
		lobbyDeletedTopic,
	); err != nil {
		s.log.WarnMsg("kafkaConn.CreateTopics", err)
		return
	}

	s.log.Infof("kafka topics created or already exists: %+v", []kafka.TopicConfig{
		lobbyCreateTopic,
		lobbyCreatedTopic,
		lobbyUpdateTopic,
		lobbyUpdatedTopic,
		lobbyDeleteTopic,
		lobbyDeletedTopic,
	})
}

func (s *server) consumerTopics() []string {
	return []string{
		s.config.PubSub.Topics.LobbyCreate.TopicName,
		s.config.PubSub.Topics.LobbyCreated.TopicName,
		s.config.PubSub.Topics.LobbyUpdate.TopicName,
		s.config.PubSub.Topics.LobbyUpdated.TopicName,
		s.config.PubSub.Topics.LobbyDelete.TopicName,
		s.config.PubSub.Topics.LobbyDeleted.TopicName,
	}
}

func (s *server) runHealthCheck(ctx context.Context) {
	health := healthcheck.NewHandler()

	health.AddLivenessCheck(s.config.Service.Name, healthcheck.AsyncWithContext(ctx, func() error {
		return nil
	}, time.Duration(s.config.Observability.OTEL.CheckIntervalSeconds)*time.Second))

	health.AddReadinessCheck(constants.Postgres, healthcheck.AsyncWithContext(
		ctx,
		func() error {
			// Checking if postgres is healthy with probes
			if err := observability.PostgresProbe(s.store, s.log); err != nil {
				return err
			}
			return nil
		},
		time.Duration(s.config.Observability.OTEL.CheckIntervalSeconds)*time.Second))

	health.AddReadinessCheck(constants.Kafka, healthcheck.AsyncWithContext(
		ctx,
		func() error {
			// Checking if pubsub is healthy with probes
			if err := observability.KafkaProbe(s.kafkaConn, s.log); err != nil {
				return err
			}
			return nil
		}, time.Duration(s.config.Observability.OTEL.CheckIntervalSeconds)*time.Second),
	)

	go func() {
		s.log.Debugf("Health Probes listening on port: %d", s.config.Observability.OTEL.ProbingPort)
		if err := http.ListenAndServe(fmt.Sprintf(":%d", s.config.Observability.OTEL.ProbingPort), health); err != nil {
			s.log.WarnMsg("ListenAndServe", err)
		}
	}()
}

func (s *server) runMetrics(ctx context.Context, cancel context.CancelFunc, res *resource.Resource) {
	metricsServer, err := observability.NewMetricsServer(
		ctx,
		s.config.Observability.OTEL,
		res,
		s.config.Service.Name,
		s.log,
	)
	if err != nil {
		s.log.Errorf("failed to initialize metrics server: %v", err)
		cancel()
		return
	}

	s.metrics.LoadServer(metricsServer)

	metricsServer.Start(ctx, cancel, http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
		},
	))
}
