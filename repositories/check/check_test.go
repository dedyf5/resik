// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package check

import (
	"testing"

	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/drivers"
	"github.com/dedyf5/resik/repositories/check/mysql"
	"github.com/dedyf5/resik/repositories/check/postgres"
)

func TestNew(t *testing.T) {
	t.Run("Return mysql CheckRepo when engine is MySQL", func(t *testing.T) {
		cfg := config.Config{}
		cfg.Database.Engine = drivers.MySQL

		got := New(nil, cfg)
		if got == nil {
			t.Fatal("expected non-nil ICheck, got nil")
		}
		if _, ok := got.(*mysql.CheckRepo); !ok {
			t.Errorf("got %T, want *mysql.CheckRepo", got)
		}
	})

	t.Run("Return postgres CheckRepo when engine is PostgreSQL", func(t *testing.T) {
		cfg := config.Config{}
		cfg.Database.Engine = drivers.PostgreSQL

		got := New(nil, cfg)
		if got == nil {
			t.Fatal("expected non-nil ICheck, got nil")
		}
		if _, ok := got.(*postgres.CheckRepo); !ok {
			t.Errorf("got %T, want *postgres.CheckRepo", got)
		}
	})

	t.Run("Return nil when engine is unsupported", func(t *testing.T) {
		cfg := config.Config{}
		cfg.Database.Engine = "unsupported"

		got := New(nil, cfg)
		if got != nil {
			t.Errorf("got %T, want nil", got)
		}
	})
}
