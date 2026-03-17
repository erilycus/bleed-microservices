package accounts_service

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"sync"
	"time"

	pb "bitbucket.org/assguard-securities/accounts_service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	WorkerCount   = 5
	MessageBuffer = 100
)

type Message struct {
	Method  string          `json:"method"`
	Payload json.RawMessage `json:"payload"`
}

type Server struct {
	grpcServer *grpc.Server
	ln         net.Listener
	service    pb.AccountsServiceServer
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewServer(parentCtx context.Context) *Server {
	ctx, cancel := context.WithCancel(parentCtx)
	ctx = context.WithValue(ctx, StartedAtKey, time.Now())

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			AuthInterceptorUniary,
			TracingInterceptorUnary,
			LoggerInterceptorUnary,
		),
	)

	if GetConf[string]("ENV") == "development" {
		reflection.Register(server)
	}

	service, err := New(ctx)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}

	return &Server{
		grpcServer: server,
		service:    service,
		ctx:        ctx,
		cancel:     cancel,
	}
}

func (s *Server) Start(listenAddr string) error {
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	s.ln = ln
	pb.RegisterAccountsServiceServer(s.grpcServer, s.service)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		log.Printf("Server started at %s", listenAddr)
		if err := s.grpcServer.Serve(ln); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()

	return nil
}

func (s *Server) Stop() {
	log.Println("Stopping server...")
	s.cancel()
	if s.ln != nil {
		_ = s.ln.Close()
	}
	s.wg.Wait()
	s.grpcServer.GracefulStop()
	log.Println("Server stopped after", time.Since(s.ctx.Value(StartedAtKey).(time.Time)))
}

/**
 * Interceptor functions
 */
