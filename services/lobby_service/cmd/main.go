package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/lobby_service/internal/server"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
)

func init() {
	flag.Parse()
}

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatal(err)
	}

	appLogger := logger.NewAppLogger(cfg.Observability.Logging)
	appLogger.InitLogger()
	appLogger.WithName(cfg.Service.Name)

	s := server.NewServer(appLogger, cfg)

	// Listen for termination signals
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// Run the server
	go func() {
		if err := s.Run(ctx); err != nil {
			appLogger.Fatal("Failed to run server", err)
		}
	}()

	appLogger.Debug("Lobby service started successfully")

	<-ctx.Done()

	// Use a separate context for graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := s.Stop(shutdownCtx); err != nil {
		appLogger.Fatalf("Error during shutdown", err)
	} else {
		appLogger.Warnf("Lobby service stopped gracefully")
	}
}
