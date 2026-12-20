// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"testing"
	"time"

	dtoTrx "github.com/dedyf5/resik/core/transaction/dto"
	trxEntity "github.com/dedyf5/resik/entities/transaction"
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestTransactionDetailFromDTO(t *testing.T) {
	t.Run("Return nil when input DTO is nil", func(t *testing.T) {
		got := TransactionDetailFromDTO(nil)
		if got != nil {
			t.Errorf("expected nil, got %+v", got)
		}
	})

	t.Run("Map transaction detail with nil Creator and Updater", func(t *testing.T) {
		trxID := uuidPkg.NewUUIDV7()
		branchID := uuidPkg.NewUUIDV7()
		orgID := uuidPkg.NewUUIDV7()

		transactedAt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
		createdAt := time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)
		updatedAt := time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC)

		src := &dtoTrx.Transaction{
			PublicID:             trxID,
			BillTotal:            10000.0,
			TransactedAt:         transactedAt,
			BranchPublicID:       branchID,
			BranchName:           "Branch E",
			OrganizationPublicID: orgID,
			OrganizationName:     "Org E",
			CreatedAt:            createdAt,
			UpdatedAt:            updatedAt,
			Creator:              nil,
			Updater:              nil,
		}

		got := TransactionDetailFromDTO(src)
		if got == nil {
			t.Error("expected non-nil TransactionDetail, got nil")
		}
		if got.GetId() != trxID.String32() {
			t.Errorf("Id = %q, want %q", got.GetId(), trxID.String32())
		}
		if got.GetBillTotal() != 10000.0 {
			t.Errorf("BillTotal = %v, want %v", got.GetBillTotal(), 10000.0)
		}
		if wantTransactedAt := transactedAt.Format(time.RFC3339); got.GetTransactedAt() != wantTransactedAt {
			t.Errorf("TransactedAt = %q, want %q", got.GetTransactedAt(), wantTransactedAt)
		}
		if wantCreatedAt := createdAt.Format(time.RFC3339); got.GetCreatedAt() != wantCreatedAt {
			t.Errorf("CreatedAt = %q, want %q", got.GetCreatedAt(), wantCreatedAt)
		}
		if wantUpdatedAt := updatedAt.Format(time.RFC3339); got.GetUpdatedAt() != wantUpdatedAt {
			t.Errorf("UpdatedAt = %q, want %q", got.GetUpdatedAt(), wantUpdatedAt)
		}
		if got.GetBranch() == nil || got.GetBranch().GetOrganization() == nil {
			t.Fatalf("expected non-nil Branch and Organization, got %+v", got.GetBranch())
		}
		if !branchID.Equal(got.GetBranch().GetId()) || got.GetBranch().GetName() != "Branch E" {
			t.Errorf("unexpected Branch: %+v", got.GetBranch())
		}
		if !orgID.Equal(got.GetBranch().GetOrganization().GetId()) ||
			got.GetBranch().GetOrganization().GetName() != "Org E" {
			t.Errorf("unexpected Organization: %+v", got.GetBranch().GetOrganization())
		}
		if got.GetCreator() != nil {
			t.Errorf("Creator = %+v, want nil", got.GetCreator())
		}
		if got.GetUpdater() != nil {
			t.Errorf("Updater = %+v, want nil", got.GetUpdater())
		}
	})

	t.Run("Map transaction detail with Creator and Updater populated", func(t *testing.T) {
		trxID := uuidPkg.NewUUIDV7()
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()

		src := &dtoTrx.Transaction{
			Transaction: trxEntity.Transaction{
				PublicID:     trxID,
				BillTotal:    11200.0,
				TransactedAt: time.Date(2026, 12, 20, 8, 30, 0, 0, time.UTC),
				CreatedAt:    time.Date(2026, 12, 20, 8, 31, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC),
			},
			Creator: &userEntity.User{
				PublicID: creatorID,
				Username: "cashier",
				FullName: "Cashier User",
			},
			Updater: &userEntity.User{
				PublicID: updaterID,
				Username: "supervisor",
				FullName: "Supervisor User",
			},
		}

		got := TransactionDetailFromDTO(src)
		if got == nil {
			t.Error("expected non-nil TransactionDetail, got nil")
		}
		if got.GetCreator() == nil || !creatorID.Equal(got.GetCreator().GetId()) {
			t.Errorf("Creator: %+v, want Id %q", got.GetCreator(), creatorID.String32())
		}
		if got.GetUpdater() == nil || !updaterID.Equal(got.GetUpdater().GetId()) {
			t.Errorf("Updater: %+v, want Id %q", got.GetUpdater(), updaterID.String32())
		}
	})
}
