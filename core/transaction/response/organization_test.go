// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"testing"

	trxEntity "github.com/dedyf5/resik/entities/transaction"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestOrganizationOmzetFromEntity(t *testing.T) {
	t.Run("Return empty slice when input is empty", func(t *testing.T) {
		src := make([]trxEntity.OrganizationOmzet, 0, 2)

		got := OrganizationOmzetFromEntity(src)
		if got == nil {
			t.Fatal("expected non-nil empty slice, got nil")
		}
		if length := len(got); length != 0 {
			t.Errorf("length = %d, want %d", length, 0)
		}
	})

	t.Run("Map organization omzet entities with nested organization metadata", func(t *testing.T) {
		org1ID := uuidPkg.NewUUIDV7()
		org2ID := uuidPkg.NewUUIDV7()
		period := "2026-10"

		src := []trxEntity.OrganizationOmzet{
			{
				OrganizationPublicID: org1ID,
				OrganizationName:     "Resik G",
				Omzet:                32000.0,
				Period:               period,
			},
			{
				OrganizationPublicID: org2ID,
				OrganizationName:     "Resik H",
				Omzet:                41000.0,
				Period:               period,
			},
		}

		got := OrganizationOmzetFromEntity(src)
		if length := len(got); length != 2 {
			t.Fatalf("length = %d, want 2", length)
		}

		first := got[0]
		if first == nil || first.GetOrganization() == nil {
			t.Fatalf("expected non-nil Organization on first item, got %+v", first)
		}
		if !org1ID.Equal(first.GetOrganization().GetId()) {
			t.Errorf("first.Organization.Id = %q, want %q", first.GetOrganization().GetId(), org1ID.String32())
		}
		if first.GetOrganization().GetName() != "Resik G" {
			t.Errorf("first.Organization.Name = %q, want %q", first.GetOrganization().GetName(), "Resik G")
		}
		if first.GetOmzet() != 32000.0 {
			t.Errorf("first.Omzet = %.2f, want %.2f", first.GetOmzet(), 32000.0)
		}
		if first.GetPeriod() != period {
			t.Errorf("first.Period = %q, want %q", first.GetPeriod(), period)
		}

		second := got[1]
		if second == nil || second.GetOrganization() == nil {
			t.Fatalf("expected non-nil Organization on second item, got %+v", second)
		}
		if !org2ID.Equal(second.GetOrganization().GetId()) {
			t.Errorf("second.Organization.Id = %q, want %q", second.GetOrganization().GetId(), org2ID)
		}
		if second.GetOrganization().GetName() != "Resik H" {
			t.Errorf("second.Organization.Name = %q, want %q", second.GetOrganization().GetName(), "Resik H")
		}
		if second.GetOmzet() != 41000.0 {
			t.Errorf("second.Omzet = %.2f, want %.2f", second.GetOmzet(), 41000.0)
		}
		if second.GetPeriod() != period {
			t.Errorf("second.Period = %q, want %q", second.GetPeriod(), period)
		}
	})
}
