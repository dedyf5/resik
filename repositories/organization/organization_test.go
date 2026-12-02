// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package organization

import (
	"testing"

	"github.com/dedyf5/resik/drivers"
	"github.com/dedyf5/resik/repositories/organization/mysql"
	"github.com/dedyf5/resik/repositories/organization/postgres"
)

func TestNew(t *testing.T) {
	t.Run("Return mysql OrganizationRepo when engine is MySQL", func(t *testing.T) {
		got := New(nil, drivers.MySQL)
		if got == nil {
			t.Error("expected non-nil IOrganization, got nil")
		}
		if _, ok := got.(*mysql.OrganizationRepo); !ok {
			t.Errorf("got %T, want *mysql.OrganizationRepo", got)
		}
	})

	t.Run("Return postgres OrganizationRepo when engine is PostgreSQL", func(t *testing.T) {
		got := New(nil, drivers.PostgreSQL)
		if got == nil {
			t.Error("expected non-nil IOrganization, got nil")
		}
		if _, ok := got.(*postgres.OrganizationRepo); !ok {
			t.Errorf("got %T, want *postgres.OrganizationRepo", got)
		}
	})

	t.Run("Return nil when engine is unsupported", func(t *testing.T) {
		got := New(nil, "unsupported")
		if got != nil {
			t.Errorf("got %T, want nil", got)
		}
	})
}
