package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
	"github.com/twmb/franz-go/pkg/kgo"
)

type MockKafkaClient struct {
	mock.Mock
}

func (m *MockKafkaClient) BeginTransaction() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockKafkaClient) Produce(ctx context.Context, rec *kgo.Record, callback func(*kgo.Record, error)) {
	m.Called(ctx, rec, callback)
}

func (m *MockKafkaClient) Flush(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockKafkaClient) AbortBufferedRecords(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockKafkaClient) EndTransaction(ctx context.Context, action kgo.TransactionEndTry) error {
	args := m.Called(ctx, action)
	return args.Error(0)
}

func (m *MockKafkaClient) Close() {
	m.Called()
}
