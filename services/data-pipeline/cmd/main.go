package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"bitbucket.org/assguard-securities/bleed-microservices/services/data-pipeline/config"
	"bitbucket.org/assguard-securities/bleed-microservices/services/data-pipeline/internal/transforms"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/xlang/kafkaio"
)

var (
	expansionAddr    = flag.String("expansion_addr", "", "Expansion service address")
	bootstrapServers = flag.String("bootstrap_servers", "", "Kafka bootstrap servers")
	topic            = flag.String("topic", "commands.raw", "Kafka topic to consume from")
)

func init() {
	flag.Parse()
	beam.Init()
}

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatal(err)
	}

	appLogger := logger.NewAppLogger(cfg.Observability.Logging)
	appLogger.InitLogger()
	appLogger.WithName(cfg.Service.Name)

	// Listen for termination signals
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	pipeline := beam.NewPipeline()
	rootScope := pipeline.Root()

	// Read key-value pairs from Kafka
	records := kafkaio.Read(rootScope, *expansionAddr, *bootstrapServers, []string{*topic})
	collection := beam.DropKey(rootScope, records)

	// Initialize the transforms
	filter := transforms.NewFilterFn(appLogger)

	// Apply Transforms
	pipeline.Apply(collection, filter)

	// Write the results back to Kafka
	if err := pipeline.Run(ctx); err != nil {
		appLogger.Fatal("Failed to run pipeline", err)
	}

	appLogger.Info("Lobby service started successfully")

	<-ctx.Done()
}
