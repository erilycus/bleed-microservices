package server

import (
	"fmt"
	"net"
	"time"

	grpcTransport "bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/lobby/transport/grpc"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/constants"
	lobbyProto "bitbucket.org/assguard-securities/bleed-microservices/shared/proto/lobby"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpc_ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"

	// grpc_opentracing "github.com/grpc-ecosystem/go-grpc-middleware/tracing/opentracing"
	// grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

const (
	maxConnectionIdle time.Duration = 5 * time.Minute
	gRPCTimeout       time.Duration = 15 * time.Second
	maxConnectionAge  time.Duration = 5 * time.Minute
	gRPCTime          time.Duration = 10 * time.Minute
)

func (s *server) newLobbyGrpcServer() (func() error, *grpc.Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", s.config.GRPC.Port))
	if err != nil {
		return nil, nil, errors.Wrap(err, "net.Listen")
	}

	grpcServer := grpc.NewServer(
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: maxConnectionIdle,
			Timeout:           gRPCTimeout,
			MaxConnectionAge:  maxConnectionAge,
			Time:              gRPCTime,
		}),
		grpc.UnaryInterceptor(grpc_middleware.ChainUnaryServer(
			grpc_ctxtags.UnaryServerInterceptor(),
			// grpc_opentracing.UnaryServerInterceptor(),
			// grpc_prometheus.UnaryServerInterceptor,
			grpc_recovery.UnaryServerInterceptor(),
			s.interceptors.Logger,
		),
		),
	)

	lobbyGRPCWriteService := grpcTransport.NewLobbyGrpcService(s.log, s.config, s.validator, s.service, s.metrics)
	lobbyProto.RegisterLobbyServiceServer(grpcServer, lobbyGRPCWriteService)
	// grpc_prometheus.Register(grpcServer)

	if s.config.Service.Environment != constants.Production && s.config.Service.Environment != constants.Staging {
		reflection.Register(grpcServer)
	}

	s.log.Debugf("gRPC server is listening on port: %d", s.config.GRPC.Port)
	s.log.Fatal(grpcServer.Serve(l))

	return l.Close, grpcServer, nil
}
