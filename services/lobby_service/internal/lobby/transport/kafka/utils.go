package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

func (s *lobbyRecordProcessor) commitMessage(ctx context.Context, r *kafka.Reader, m kafka.Message) {
	s.metrics.SuccessKafkaMessages.Add(ctx, 1)
	if err := r.CommitMessages(ctx, m); err != nil {
		s.log.WarnMsg("commitMessage", err)
	}
	s.log.KafkaLogCommittedMessage(m.Topic, m.Partition, m.Offset)
}

func (s *lobbyRecordProcessor) commitErrMessage(ctx context.Context, r *kafka.Reader, m kafka.Message) {
	s.metrics.ErrorKafkaMessages.Add(ctx, 1)
	if err := r.CommitMessages(ctx, m); err != nil {
		s.log.WarnMsg("commitMessage", err)
	}

	s.log.KafkaLogCommittedMessage(m.Topic, m.Partition, m.Offset)
}

func (s *lobbyRecordProcessor) logProcessMessage(m kafka.Message, workerID int) {
	s.log.KafkaProcessRecord(m.Topic, m.Partition, string(m.Value), workerID, m.Offset, m.Time)
}
