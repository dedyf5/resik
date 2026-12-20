// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"testing"

	trxEntity "github.com/dedyf5/resik/entities/transaction"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestBranchOmzetFromEntity(t *testing.T) {
	t.Run("Return empty slice when input is empty", func(t *testing.T) {
		src := make([]trxEntity.BranchOmzet, 0, 2)

		got := BranchOmzetFromEntity(src)
		if got == nil {
			t.Fatal("expected non-nil empty slice, got nil")
		}
		if length := len(got); length != 0 {
			t.Fatalf("length = %d, want %d", length, 0)
		}
	})

	t.Run("Map branch omzet entities with nested branch and organization metadata", func(t *testing.T) {
		orgID := uuidPkg.NewUUIDV7()
		branch1ID := uuidPkg.NewUUIDV7()
		branch2ID := uuidPkg.NewUUIDV7()
		resikD := "Resik D"
		period := "2026-12"

		src := []trxEntity.BranchOmzet{
			{
				OrganizationPublicID: orgID,
				OrganizationName:     resikD,
				BranchPublicID:       branch1ID,
				BranchName:           "Branch D1",
				Omzet:                11000,
				Period:               period,
			},
			{
				OrganizationPublicID: orgID,
				OrganizationName:     resikD,
				BranchPublicID:       branch2ID,
				BranchName:           "Branch D2",
				Omzet:                22000,
				Period:               period,
			},
		}

		got := BranchOmzetFromEntity(src)
		if length := len(got); length != 2 {
			t.Fatalf("length = %d, want %d", length, 2)
		}

		first := got[0]
		if first == nil || first.GetBranch() == nil || first.GetBranch().GetOrganization() == nil {
			t.Fatalf("expected non-nil nested structs on first item, got %+v", first)
		}
		if !branch1ID.Equal(first.GetBranch().GetId()) {
			t.Fatalf("first Branch.Id = %q, got %q", first.GetBranch().GetId(), branch1ID.String32())
		}
		if first.GetBranch().GetName() != "Branch D1" {
			t.Fatalf("first Branch.Name = %q, got %q", first.GetBranch().GetName(), "Branch D1")
		}
		if !orgID.Equal(first.GetBranch().GetOrganization().GetId()) {
			t.Fatalf("first Organization.Id = %q, got %q", first.GetBranch().GetOrganization().GetId(), orgID.String32())
		}
		if first.GetBranch().GetOrganization().GetName() != resikD {
			t.Fatalf("first Organization.Name = %q, got %q", first.GetBranch().GetOrganization().GetName(), "Resik D")
		}
		if first.GetOmzet() != 11000 {
			t.Fatalf("first Omzet = %v, want %v", first.GetOmzet(), 11000)
		}
		if first.GetPeriod() != period {
			t.Fatalf("first Period = %q, want %q", first.GetPeriod(), period)
		}

		second := got[1]
		if !branch2ID.Equal(second.GetBranch().GetId()) || second.GetBranch().GetName() != "Branch D2" {
			t.Errorf("unexpected second branch: %+v", second.GetBranch())
		}
		if second.GetOmzet() != 22000 {
			t.Errorf("second Omzet: %v, want %v", second.GetOmzet(), 22000)
		}
	})
}
