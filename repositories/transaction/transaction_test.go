// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"testing"

	"github.com/dedyf5/resik/drivers"
	"github.com/dedyf5/resik/repositories/transaction/mysql"
	"github.com/dedyf5/resik/repositories/transaction/postgres"
)

func TestNew(t *testing.T) {
	t.Run("Return mysql TransactionRepo when engine is MySQL", func(t *testing.T) {
		got := New(nil, drivers.MySQL)
		if got == nil {
			t.Error("expected non-nil ITransaction, got nil")
		}
		if _, ok := got.(*mysql.TransactionRepo); !ok {
			t.Errorf("got %T, want *mysql.TransactionRepo", got)
		}
	})

	t.Run("Return postgres TransactionRepo when engine is PostgreSQL", func(t *testing.T) {
		got := New(nil, drivers.PostgreSQL)
		if got == nil {
			t.Error("expected non-nil ITransaction, got nil")
		}
		if _, ok := got.(*postgres.TransactionRepo); !ok {
			t.Errorf("got %T, want *postgres.TransactionRepo", got)
		}
	})

	t.Run("Return nil when engine is unsupported", func(t *testing.T) {
		got := New(nil, "unsupported")
		if got != nil {
			t.Errorf("got %T, want nil", got)
		}
	})
}
