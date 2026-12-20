// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"testing"
	"time"

	dtoTrx "github.com/dedyf5/resik/core/transaction/dto"
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestTransactionsGetFromDTO(t *testing.T) {
	t.Run("Return nil slice when input is empty", func(t *testing.T) {
		src := &dtoTrx.Transactions{}

		got := TransactionsGetFromDTO(src)
		if length := len(got); length != 0 {
			t.Errorf("length = %v, want 0", length)
		}
		if got != nil {
			t.Errorf("expected nil slice for empty input, got %+v", got)
		}
	})

	t.Run("Map multiple transaction DTOs to TransactionList items", func(t *testing.T) {
		id1 := uuidPkg.NewUUIDV7()
		id2 := uuidPkg.NewUUIDV7()
		branchID := uuidPkg.NewUUIDV7()
		branchName := "Branch F"
		orgID := uuidPkg.NewUUIDV7()
		orgName := "Org F"
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()

		transactedAt1 := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
		transactedAt2 := time.Date(2026, 12, 20, 14, 30, 0, 0, time.UTC)

		src := &dtoTrx.Transactions{
			{
				PublicID:             id1,
				BillTotal:            15000.0,
				TransactedAt:         transactedAt1,
				BranchPublicID:       branchID,
				BranchName:           branchName,
				OrganizationPublicID: orgID,
				OrganizationName:     orgName,
				Creator:              nil,
				Updater:              nil,
			},
			{
				PublicID:             id2,
				BillTotal:            16000.0,
				TransactedAt:         transactedAt2,
				BranchPublicID:       branchID,
				BranchName:           branchName,
				OrganizationPublicID: orgID,
				OrganizationName:     orgName,
				Creator: &userEntity.User{
					PublicID: creatorID,
					Username: "shiina",
					FullName: "Shiina",
				},
				Updater: &userEntity.User{
					PublicID: updaterID,
					Username: "mashiro",
					FullName: "Mashiro",
				},
			},
		}

		got := TransactionsGetFromDTO(src)
		if length := len(got); length != 2 {
			t.Fatalf("length = %d, want 2", length)
		}

		first := got[0]
		if first == nil {
			t.Fatalf("expected non-nil first item")
		}
		if !id1.Equal(first.GetId()) {
			t.Errorf("first.Id = %q, want %q", first.GetId(), id1.String32())
		}
		if first.GetBillTotal() != 15000.0 {
			t.Errorf("first.BillTotal = %v, want %v", first.GetBillTotal(), 15000.0)
		}
		if trxAt := transactedAt1.Format(time.RFC3339); first.GetTransactedAt() != trxAt {
			t.Errorf("first.TransactedAt = %q, want %q", first.GetTransactedAt(), trxAt)
		}
		if first.GetBranch() == nil || first.GetBranch().GetOrganization() == nil {
			t.Fatalf("expected non-nil Branch and Organization on first item, got %+v", first.GetBranch())
		}
		if !branchID.Equal(first.GetBranch().GetId()) || first.GetBranch().GetName() != branchName {
			t.Errorf("unexpected first Branch: %+v", first.GetBranch())
		}
		if !orgID.Equal(first.GetBranch().GetOrganization().GetId()) ||
			first.GetBranch().GetOrganization().GetName() != orgName {
			t.Errorf("unexpected first Organization: %+v", first.GetBranch().GetOrganization())
		}
		if first.GetCreator() != nil {
			t.Errorf("first.Creator = %+v, want nil", first.GetCreator())
		}
		if first.GetUpdater() != nil {
			t.Errorf("first.Updater = %+v, want nil", first.GetUpdater())
		}

		second := got[1]
		if second == nil {
			t.Fatalf("expected non-nil second item")
		}
		if !id2.Equal(second.GetId()) {
			t.Errorf("second.Id = %q, want %q", second.GetId(), id2.String32())
		}
		if second.GetBillTotal() != 16000.0 {
			t.Errorf("second.BillTotal = %v, want %v", second.GetBillTotal(), 16000.0)
		}
		if trxAt := transactedAt2.Format(time.RFC3339); second.GetTransactedAt() != trxAt {
			t.Errorf("second.TransactedAt = %q, want %q", second.GetTransactedAt(), trxAt)
		}
		if second.GetCreator() == nil || !creatorID.Equal(second.GetCreator().GetId()) {
			t.Errorf("second.Creator = %+v, want Id %q", second.GetCreator(), creatorID.String32())
		}
		if second.GetUpdater() == nil || !updaterID.Equal(second.GetUpdater().GetId()) {
			t.Errorf("second.Updater = %+v, want Id %q", second.GetUpdater(), updaterID.String32())
		}
	})
}
