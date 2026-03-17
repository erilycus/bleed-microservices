package metrics

import (
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

type LobbyServiceMetrics struct {
	server *observability.MetricsServer

	SuccessGrpcRequests metric.Int64Counter
	ErrorGrpcRequests   metric.Int64Counter

	HostLobbyGrpcRequests  metric.Int64Counter
	JoinLobbyGrpcRequests  metric.Int64Counter
	LeaveLobbyGrpcRequests metric.Int64Counter

	SuccessKafkaMessages metric.Int64Counter
	ErrorKafkaMessages   metric.Int64Counter

	HostLobbyKafkaMessages  metric.Int64Counter
	JoinLobbyKafkaMessages  metric.Int64Counter
	LeaveLobbyKafkaMessages metric.Int64Counter
}

func NewLobbyServiceMetrics(cfg *config.Config) (*LobbyServiceMetrics, error) {
	// Get MeterProvider from OpenTelemetry
	meter := otel.GetMeterProvider().Meter(cfg.Service.Name)
	// Create metric instruments
	successGrpcRequests, _ := meter.Int64Counter(
		"success_grpc_requests_total",
		metric.WithDescription("The total number of success grpc requests"),
	)
	errorGrpcRequests, _ := meter.Int64Counter(
		"error_grpc_requests_total",
		metric.WithDescription("The total number of error grpc requests"),
	)
	hostLobbyGrpcRequests, _ := meter.Int64Counter(
		"host_lobby_grpc_requests_total",
		metric.WithDescription("The total number of host lobby grpc requests"),
	)
	joinLobbyGrpcRequests, _ := meter.Int64Counter(
		"join_lobby_grpc_requests_total",
		metric.WithDescription("The total number of join lobby grpc requests"),
	)
	leaveLobbyGrpcRequests, _ := meter.Int64Counter(
		"leave_lobby_grpc_requests_total",
		metric.WithDescription("The total number of leave lobby grpc requests"),
	)
	successKafkaMessages, _ := meter.Int64Counter(
		"success_kafka_messages_total",
		metric.WithDescription("The total number of success kafka messages"),
	)
	errorKafkaMessages, _ := meter.Int64Counter(
		"error_kafka_messages_total",
		metric.WithDescription("The total number of error kafka messages"),
	)
	hostLobbyKafkaMessages, _ := meter.Int64Counter(
		"host_lobby_kafka_messages_total",
		metric.WithDescription("The total number of host lobby kafka messages"),
	)
	joinLobbyKafkaMessages, _ := meter.Int64Counter(
		"join_lobby_kafka_messages_total",
		metric.WithDescription("The total number of join lobby kafka messages"),
	)
	leaveLobbyKafkaMessages, _ := meter.Int64Counter(
		"leave_lobby_kafka_messages_total",
		metric.WithDescription("The total number of leave lobby kafka messages"),
	)

	return &LobbyServiceMetrics{
		SuccessGrpcRequests: successGrpcRequests,
		ErrorGrpcRequests:   errorGrpcRequests,

		HostLobbyGrpcRequests:  hostLobbyGrpcRequests,
		JoinLobbyGrpcRequests:  joinLobbyGrpcRequests,
		LeaveLobbyGrpcRequests: leaveLobbyGrpcRequests,

		SuccessKafkaMessages: successKafkaMessages,
		ErrorKafkaMessages:   errorKafkaMessages,

		HostLobbyKafkaMessages:  hostLobbyKafkaMessages,
		JoinLobbyKafkaMessages:  joinLobbyKafkaMessages,
		LeaveLobbyKafkaMessages: leaveLobbyKafkaMessages,
	}, nil
}

func (l *LobbyServiceMetrics) LoadServer(s *observability.MetricsServer) {
	l.server = s
}
