package kafka

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/segmentio/kafka-go"
)

type Publisher interface {
	Publish(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type publisher struct {
	log     logger.Logger
	brokers []string
	w       *kafka.Writer
}

// NewProducer create new kafka publisher
func NewPublisher(log logger.Logger, brokers []string) Publisher {
	return &publisher{log: log, brokers: brokers, w: NewWriter(brokers, kafka.LoggerFunc(log.Errorf))}
}

func (p *publisher) Publish(ctx context.Context, msgs ...kafka.Message) error {
	return p.w.WriteMessages(ctx, msgs...)
}

func (p *publisher) Close() error {
	return p.w.Close()
}
