// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package postgres

import (
	"testing"

	"gorm.io/gorm"
)

func TestNew(t *testing.T) {
	t.Run("Return OrganizationRepo with nil DB when db is nil", func(t *testing.T) {
		repo := New(nil)
		if repo == nil {
			t.Fatal("expected non-nil *OrganizationRepo, got nil")
		}
		if repo.DB != nil {
			t.Fatalf("DB = %v, want nil", repo.DB)
		}
	})

	t.Run("Return OrganizationRepo with configured DB", func(t *testing.T) {
		db := &gorm.DB{}

		repo := New(db)
		if repo == nil {
			t.Fatal("expected non-nil *OrganizationRepo, got nil")
		}
		if repo.DB != db {
			t.Fatalf("DB = %v, want %v", repo.DB, db)
		}
	})
}
