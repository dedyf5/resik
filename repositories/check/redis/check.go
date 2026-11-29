// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package redis provides a Redis implementation of the health check repository
// using connectivity pings.
package redis

import (
	"context"

	"github.com/dedyf5/resik/config"
	checkEntity "github.com/dedyf5/resik/entities/check"
	"github.com/redis/go-redis/v9"
)

// CheckRepo checks Redis health using a configured ping timeout.
type CheckRepo struct {
	redis  *redis.Client
	config checkEntity.CheckConfig
}

// New creates a new CheckRepo configured with the Redis health check name and
// timeout from the application configuration when a non-nil client is provided.
func New(redisClient *redis.Client, config config.Config) *CheckRepo {
	cfg := checkEntity.CheckConfig{
		Name:    "redis",
		Timeout: 0,
	}

	if redisClient != nil {
		cfg.Timeout = config.Redis.HealthCheckTimeout
	}

	return &CheckRepo{redis: redisClient, config: cfg}
}

// Check pings the Redis server within the configured timeout and returns the
// resulting health check status. It returns StatusDisabled when the Redis
// client is nil, StatusUp when the ping succeeds, and StatusDown with the
// corresponding error when the ping fails.
func (r *CheckRepo) Check() checkEntity.CheckDetail {
	detail := checkEntity.CheckDetail{
		Name:   r.config.Name,
		Status: checkEntity.StatusDisabled,
	}

	if r.redis == nil {
		return detail
	}

	detail.Status = checkEntity.StatusUp

	c, cancel := context.WithTimeout(context.Background(), r.config.Timeout)
	defer cancel()

	if err := r.redis.Ping(c).Err(); err != nil {
		detail.Status = checkEntity.StatusDown
		detail.Error = err
	}

	return detail
}
