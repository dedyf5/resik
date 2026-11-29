// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package redis

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/drivers"
	checkEntity "github.com/dedyf5/resik/entities/check"
	goredis "github.com/redis/go-redis/v9"
)

func TestCheckRepo_Check(t *testing.T) {
	const redisName = "redis"

	t.Run("Return StatusDisabled when redis client is nil", func(t *testing.T) {
		cfg := config.Config{}

		repo := New(nil, cfg)
		got := repo.Check()

		if got.Name != redisName {
			t.Errorf("Name = %q, want %q", got.Name, redisName)
		}
		if got.Status != checkEntity.StatusDisabled {
			t.Errorf("Status = %v, want %v", got.Status, checkEntity.StatusDisabled)
		}
		if got.Error != nil {
			t.Errorf("Error = %v, want nil", got.Error)
		}
	})

	t.Run("Return StatusUp when redis ping succeeds", func(t *testing.T) {
		mr := miniredis.RunT(t)

		client := goredis.NewClient(&goredis.Options{
			Addr: mr.Addr(),
		})
		t.Cleanup(func() {
			if err := client.Close(); err != nil {
				t.Errorf("failed to close redis client: %v", err)
			}
		})

		cfg := config.Config{
			Redis: &drivers.RedisConfig{
				HealthCheckTimeout: 2 * time.Second,
			},
		}

		repo := New(client, cfg)
		got := repo.Check()

		if got.Name != redisName {
			t.Errorf("Name = %q, want %q", got.Name, redisName)
		}
		if got.Status != checkEntity.StatusUp {
			t.Errorf("Status = %v, want %v", got.Status, checkEntity.StatusUp)
		}
		if got.Error != nil {
			t.Errorf("Error = %v, want nil", got.Error)
		}
	})

	t.Run("Return StatusDown when redis ping fails", func(t *testing.T) {
		mr := miniredis.RunT(t)

		client := goredis.NewClient(&goredis.Options{
			Addr: mr.Addr(),
		})
		t.Cleanup(func() {
			if err := client.Close(); err != nil {
				t.Errorf("failed to close redis client: %v", err)
			}
		})

		// Close the in-memory Redis server so Ping returns a connection error.
		mr.Close()

		cfg := config.Config{
			Redis: &drivers.RedisConfig{
				HealthCheckTimeout: 2 * time.Second,
			},
		}

		repo := New(client, cfg)
		got := repo.Check()

		if got.Name != redisName {
			t.Errorf("Name = %q, want %q", got.Name, redisName)
		}
		if got.Status != checkEntity.StatusDown {
			t.Errorf("Status = %v, want %v", got.Status, checkEntity.StatusDown)
		}
		if got.Error == nil {
			t.Fatal("expected non-nil Error, got nil")
		}
	})
}
