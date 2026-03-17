package mocks

import (
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/twmb/franz-go/plugin/kzap"
)

type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) InitLogger() {}

func (m *MockLogger) Sync() error { return nil }

func (m *MockLogger) KzapLogger() *kzap.Logger { return nil }

func (m *MockLogger) Debug(args ...any) {
	m.Called(args...)
}
func (m *MockLogger) Debugf(template string, args ...interface{}) {
	m.Called(template, args)
}
func (m *MockLogger) Info(args ...interface{}) {
	m.Called(args...)
}
func (m *MockLogger) Infof(template string, args ...interface{}) {
	m.Called(template, args)
}
func (m *MockLogger) Warn(args ...interface{}) {
	m.Called(args...)
}
func (m *MockLogger) Warnf(template string, args ...interface{}) {
	m.Called(template, args)
}
func (m *MockLogger) WarnMsg(msg string, err error) {
	m.Called(msg, err)
}
func (m *MockLogger) Error(args ...interface{}) {
	m.Called(args...)
}
func (m *MockLogger) Errorf(template string, args ...interface{}) {
	m.Called(template, args)
}
func (m *MockLogger) Err(msg string, err error) {
	m.Called(msg, err)
}
func (m *MockLogger) DPanic(args ...interface{}) {
	m.Called(args...)
}
func (m *MockLogger) DPanicf(template string, args ...interface{}) {
	m.Called(template, args)
}
func (m *MockLogger) Fatal(args ...interface{}) {
	m.Called(args...)
}
func (m *MockLogger) Fatalf(template string, args ...interface{}) {
	m.Called(template, args)
}
func (m *MockLogger) Printf(template string, args ...interface{}) {
	m.Called(template, args)
}

func (m *MockLogger) WithName(name string) {}

func (m *MockLogger) HttpMiddlewareAccessLogger(method string, uri string, status int, size int64, t time.Duration) {
	m.Called(method, uri, status, size, t)
}

func (m *MockLogger) GrpcMiddlewareAccessLogger(method string, t time.Duration, metaData map[string][]string, err error) {
	m.Called(method, t, metaData, err)
}

func (m *MockLogger) GrpcClientInterceptorLogger(method string, req interface{}, reply interface{}, t time.Duration, metaData map[string][]string, err error) {
	m.Called(method, req, reply, t, metaData, err)
}

func (m *MockLogger) KafkaProcessMessage(topic string, partition int, message string, offset int64, t time.Time) {
	m.Called(topic, partition, message, offset, t)
}
