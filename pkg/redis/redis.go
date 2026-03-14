package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/fahmiprasanda/tha-elabram/pkg/config"
	"github.com/redis/go-redis/v9"
)

var Client *redis.Client
var Ctx = context.Background()

func ConnectRedis(cfg *config.Config) {
	Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	// test connection
	_, err := Client.Ping(Ctx).Result()
	if err != nil {
		fmt.Printf("Warning: Failed to connect to Redis: %v\n", err)
	} else {
		fmt.Println("Redis connection established")
	}
}

// SetCache generic cache setter
func SetCache(key string, value interface{}, expiration time.Duration) error {
	if Client == nil {
		return fmt.Errorf("redis client is not initialized")
	}
	return Client.Set(Ctx, key, value, expiration).Err()
}

// GetCache generic cache getter
func GetCache(key string) (string, error) {
	if Client == nil {
		return "", fmt.Errorf("redis client is not initialized")
	}
	return Client.Get(Ctx, key).Result()
}
