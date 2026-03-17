package observability

import (
	"context"
	"time"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

const (
	probingTimepout time.Duration = 3 * time.Second
)

func KafkaProbe(
	kafkaConn *kafka.Conn,
	logger logger.Logger,
) error {

	brokers, err := kafkaConn.Brokers()
	if err != nil {
		return errors.Wrap(err, "kafka brokers not found")
	}
	if len(brokers) == 0 {
		return errors.New("kafka brokers not found")
	}

	return nil
}

func PostgresProbe(
	pgClient *pgxpool.Pool,
	logger logger.Logger,
) error {
	ctx, cancel := context.WithTimeout(context.Background(), probingTimepout)
	defer cancel()

	if err := pgClient.Ping(ctx); err != nil {
		return errors.Wrap(err, "postgres ping failed")
	}

	return nil
}
