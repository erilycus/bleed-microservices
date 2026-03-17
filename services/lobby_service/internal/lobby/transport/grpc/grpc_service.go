package grpc

import (
	"context"
	"time"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/commands"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/service"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/metrics"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	pb "bitbucket.org/assguard-securities/bleed-microservices/shared/proto/lobby"
	"github.com/avast/retry-go"
	"github.com/go-playground/validator"
	"github.com/oklog/ulid/v2"
	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
)

const (
	retryAttempts = 3
	retryDelay    = 300 * time.Millisecond
)

var (
	retryOptions = []retry.Option{
		retry.Attempts(retryAttempts),
		retry.Delay(retryDelay),
		retry.DelayType(retry.BackOffDelay),
		retry.LastErrorOnly(true),
	}
)

type grpcService struct {
	pb.UnimplementedLobbyServiceServer
	log     logger.Logger
	cfg     *config.Config
	v       *validator.Validate
	ps      *service.LobbyService
	metrics *metrics.LobbyServiceMetrics
}

func NewLobbyGrpcService(log logger.Logger, cfg *config.Config, v *validator.Validate, ps *service.LobbyService, metrics *metrics.LobbyServiceMetrics) *grpcService {
	return &grpcService{log: log, cfg: cfg, v: v, ps: ps, metrics: metrics}
}

func (s *grpcService) CreateLobby(ctx context.Context, req *pb.CreateLobbyRequest) (*pb.LobbyResponse, error) {
	s.metrics.HostLobbyGrpcRequests.Add(ctx, 1)

	ctx, span := observability.StartGrpcServerTracerSpan(ctx, s.cfg.Service.Name, "grpcService.CreateProduct")
	defer span.End()

	lobbyId, err := ulid.Parse(req.GetLobbyId())
	if err != nil {
		s.metrics.ErrorGrpcRequests.Add(ctx, 1)
		return nil, errors.Wrap(err, "failed to parse lobby ID")
	}

	hostId, ok := ctx.Value("account_id").(ulid.ULID)
	if !ok {
		s.metrics.ErrorGrpcRequests.Add(ctx, 1)
		return nil, errors.New("failed to get account_id from context")
	}

	command := commands.NewCreateLobbyCommand(lobbyId, hostId, req.LobbyCapacity, req.LobbyDuration)
	if err := s.v.StructCtx(ctx, command); err != nil {
		return nil, errors.Wrap(err, "validation error")
	}

	if err := retry.Do(func() error {
		return s.ps.Commands.CreateLobby.Handle(ctx, command)
	}, append(retryOptions, retry.Context(ctx))...); err != nil {
		s.metrics.ErrorKafkaMessages.Add(ctx, 1)
		return nil, errors.Wrap(err, "failed to handle HostLobby command")
	}

	s.metrics.SuccessGrpcRequests.Add(ctx, 1)
	return &pb.LobbyResponse{
		Success:      true,
		ErrorMessage: nil,
	}, nil
}

func (s *grpcService) JoinLobby(ctx context.Context, req *pb.JoinLobbyRequest) (*pb.LobbyJoinedEvent, error) {
	return nil, errors.New(codes.Unimplemented.String())
}

func (s *grpcService) LeaveLobby(ctx context.Context, req *pb.LeaveLobbyRequest) (*pb.LobbyResponse, error) {
	return nil, errors.New(codes.Unimplemented.String())
}

func (s *grpcService) DescribeLobby(ctx context.Context, req *pb.DescribeLobbyRequest) (*pb.Lobby, error) {
	return nil, errors.New(codes.Unimplemented.String())
}
