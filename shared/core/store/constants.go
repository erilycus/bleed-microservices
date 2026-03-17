package store

import "time"

const (
	valkeyServer        = "localhost:7000, localhost:7001"
	shardingInterval    = 10 * time.Second
	minConns            = 10
	maxConns            = 50
	healthCheckInterval = 1 * time.Minute
	maxConnIdleTime     = 1 * time.Minute
	maxConnLifetime     = 3 * time.Minute
	connectTimeout      = 30 * time.Second
	minPoolSize         = 20
	maxPoolSize         = 300
)
