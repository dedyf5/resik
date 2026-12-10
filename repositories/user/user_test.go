// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package user

import (
	"testing"

	"github.com/dedyf5/resik/drivers"
	"github.com/dedyf5/resik/repositories/user/mysql"
	"github.com/dedyf5/resik/repositories/user/postgres"
)

func TestNew(t *testing.T) {
	t.Run("Return mysql UserRepo when engine is MySQL", func(t *testing.T) {
		got := New(nil, drivers.MySQL)
		if got == nil {
			t.Error("expected non-nil IUser, got nil")
		}
		if _, ok := got.(*mysql.UserRepo); !ok {
			t.Errorf("got %T, want *mysql.UserRepo", got)
		}
	})

	t.Run("Return postgres UserRepo when engine is PostgreSQL", func(t *testing.T) {
		got := New(nil, drivers.PostgreSQL)
		if got == nil {
			t.Error("expected non-nil IUser, got nil")
		}
		if _, ok := got.(*postgres.UserRepo); !ok {
			t.Errorf("got %T, want *postgres.UserRepo", got)
		}
	})

	t.Run("Return nil when engine is unsupported", func(t *testing.T) {
		got := New(nil, "unsupported")
		if got != nil {
			t.Errorf("got %T, want nil", got)
		}
	})
}
