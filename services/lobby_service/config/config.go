package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/constants"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/core/kafka"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/core/store"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/observability"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "config", "", "Path to the lobby service configuration file")
}

type KafkaTopics struct {
	LobbyCreate  kafka.TopicConfig `mapstructure:"lobbyCreate"`
	LobbyCreated kafka.TopicConfig `mapstructure:"lobbyCreated"`
	LobbyUpdate  kafka.TopicConfig `mapstructure:"lobbyUpdate"`
	LobbyUpdated kafka.TopicConfig `mapstructure:"lobbyUpdated"`
	LobbyDelete  kafka.TopicConfig `mapstructure:"lobbyDelete"`
	LobbyDeleted kafka.TopicConfig `mapstructure:"lobbyDeleted"`
	LobbyDLQ     kafka.TopicConfig `mapstructure:"lobbyDLQ"`
}

type GRPC struct {
	Port int `mapstructure:"port"`
}

type Observability struct {
	Enabled bool                  `mapstructure:"enabled"`
	OTEL    *observability.Config `mapstructure:"otel"`
	Logging *logger.Config        `mapstructure:"logging"`
}

type Storage struct {
	Database *store.PostgresConfig `mapstructure:"database"`
	// Cache    *store.RedisConfig    `mapstructure:"cache"`
}

type Service struct {
	Name        string `mapstructure:"name"`
	Version     string `mapstructure:"version"`
	Environment string `mapstructure:"environment"`
	Debug       bool   `mapstructure:"debug"`
}

type PubSub struct {
	Topics KafkaTopics   `mapstructure:"topics"`
	Kafka  *kafka.Config `mapstructure:"kafka"`
}

type Config struct {
	Service       Service       `mapstructure:"service"`
	GRPC          GRPC          `mapstructure:"grpc"`
	Storage       Storage       `mapstructure:"storage"`
	PubSub        PubSub        `mapstructure:"pubsub"`
	Observability Observability `mapstructure:"observability"`
}

func InitConfig() (*Config, error) {
	if configPath == "" {
		configPathFromEnv := os.Getenv(constants.ConfigPath)
		if configPathFromEnv != "" {
			configPath = configPathFromEnv
		} else {
			getwd, err := os.Getwd()
			if err != nil {
				return nil, errors.Wrap(err, "os.Getwd")
			}
			configPath = fmt.Sprintf("%s/config/config.yaml", getwd)
		}
	}

	cfg := &Config{}

	viper.SetConfigType(constants.Yaml)
	viper.SetConfigFile(configPath)

	if err := viper.ReadInConfig(); err != nil {
		return nil, errors.Wrap(err, "viper.ReadInConfig")
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, errors.Wrap(err, "viper.Unmarshal")
	}

	grpcPort := os.Getenv(constants.GrpcPort)
	if grpcPort != "" {
		port, err := strconv.Atoi(grpcPort)
		if err != nil {
			return nil, errors.Wrap(err, "strconv.Atoi")
		}
		cfg.GRPC.Port = port
	}

	postgresHost := os.Getenv(constants.PostgresqlHost)
	if postgresHost != "" {
		cfg.Storage.Database.Host = postgresHost
	}
	postgresPort := os.Getenv(constants.PostgresqlPort)
	if postgresPort != "" {
		cfg.Storage.Database.Port = postgresPort
	}
	otlpEndpoint := os.Getenv(constants.OTLPEndpoint)
	if otlpEndpoint != "" {
		cfg.Observability.OTEL.OTLPEndpoint = otlpEndpoint
	}
	kafkaBrokers := os.Getenv(constants.KafkaBrokers)
	if kafkaBrokers != "" {
		cfg.PubSub.Kafka.Brokers = []string{kafkaBrokers}
	}

	return cfg, nil
}
