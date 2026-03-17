package store

import (
	"context"

	"github.com/pkg/errors"
	"github.com/valkey-io/valkey-go"
)

var (
	MaxPipeSize = 10
)

var (
	ErrClientNameEmpty = errors.New("client name is empty")

	ErrKeyNotFound      = errors.New("key is empty or not found")
	ErrHashMapEmpty     = errors.New("hashMap is empty")
	ErrFailedToCheckTTL = errors.New("failed to check TTL")
)

type ValkeyConfig struct {
	ServiceName string   `mapstructure:"serviceName"`
	Addr        []string `mapstructure:"addr"`
	User        string   `mapstructure:"user"`
	Password    string   `mapstructure:"pass"`
	Db          int      `mapstructure:"db"`
}

func NewValkeyStore(ctx context.Context, cfg *ValkeyConfig) (valkey.Client, error) {
	return valkey.NewClient(
		valkey.ClientOption{
			ClientName: cfg.ServiceName,
			// Brokers
			InitAddress: cfg.Addr,
			ShuffleInit: true,
			// Sharding
			ClusterOption: valkey.ClusterOption{
				ShardsRefreshInterval: shardingInterval,
			},
			// Authenication
			Username: cfg.User,
			Password: cfg.Password,
			// Read From Replicas
			SendToReplicas: func(cmd valkey.Completed) bool {
				return cmd.IsReadOnly()
			},
			// ReplicaSelector: func(slot uint16, replicas []valkey.ReplicaInfo) int {
			// 	for i, replica := range replicas {
			// 		if replica.AZ == "ap-south-1" {
			// 			return i // return the index of the replica.
			// 		}
			// 	}
			// 	return -1 // send to the primary.
			// },
			// Senitnel
			// Sentinel: valkey.SentinelOption{
			// 	MasterSet: "valkey-master",
			// },
		},
	)
}
