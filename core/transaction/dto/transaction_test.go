// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package dto

import (
	"testing"

	trxEntity "github.com/dedyf5/resik/entities/transaction"
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestTransactionFromEntity(t *testing.T) {
	t.Run("Set Creator and Updater to nil when not found in users map", func(t *testing.T) {
		trxID := uuidPkg.NewUUIDV7()
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()

		src := trxEntity.Transaction{
			PublicID:          trxID,
			CreatedByPublicID: creatorID,
			UpdatedByPublicID: updaterID,
		}

		got := TransactionFromEntity(src, map[uuidPkg.UUIDV7]userEntity.User{})
		if !got.PublicID.Equal(trxID.String()) {
			t.Errorf("PublicID = %v, want %v", got.PublicID, trxID)
		}
		if got.Creator != nil {
			t.Errorf("Creator = %+v, want nil", got.Creator)
		}
		if got.Updater != nil {
			t.Errorf("Updater = %+v, want nil", got.Updater)
		}
	})

	t.Run("Populate Creator and Updater when matching public IDs exist is users map", func(t *testing.T) {
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()

		creatorUser := userEntity.User{
			PublicID: creatorID,
			Username: "trx_creator",
			FullName: "Transaction Creator",
		}
		updaterUser := userEntity.User{
			PublicID: updaterID,
			Username: "trx_updater",
			FullName: "Transaction Updater",
		}

		users := map[uuidPkg.UUIDV7]userEntity.User{
			creatorID: creatorUser,
			updaterID: updaterUser,
		}

		src := trxEntity.Transaction{
			CreatedByPublicID: creatorID,
			UpdatedByPublicID: updaterID,
		}

		got := TransactionFromEntity(src, users)
		if got.Creator == nil {
			t.Errorf("expected non-nil Creator, got nil")
		}
		if !got.Creator.PublicID.Equal(creatorID.String()) ||
			got.Creator.Username != creatorUser.Username ||
			got.Creator.FullName != creatorUser.FullName {
			t.Errorf("Creator = %+v, want %+v", got.Creator, creatorUser)
		}

		if got.Updater == nil {
			t.Errorf("expected non-nil Updater, got nil")
		}
		if !got.Updater.PublicID.Equal(updaterID.String()) ||
			got.Updater.Username != updaterUser.Username ||
			got.Updater.FullName != updaterUser.FullName {
			t.Errorf("Updater = %+v, want %+v", got.Updater, updaterUser)
		}

		// Ensure returned pointers do not alias map entries directly.
		mutated := users[creatorID]
		mutated.Username = "changed"
		users[creatorID] = mutated
		if got.Creator.Username != "trx_creator" {
			t.Errorf("Creator aliased map entry: got %q, want %q", got.Creator.Username, "trx_creator")
		}
	})
}

func TestTransactionsFromEntity(t *testing.T) {
	t.Run("Return non-nil empty slice when input is nil or empty", func(t *testing.T) {
		got := TransactionsFromEntity(nil, nil)
		if got == nil {
			t.Fatal("expected non-nil empty Transactions slice, got nil")
		}
		if length := len(got); length != 0 {
			t.Errorf("length = %d, want 0", length)
		}
	})

	t.Run("Map multiple transaction entities with resolved users", func(t *testing.T) {
		id1 := uuidPkg.NewUUIDV7()
		id2 := uuidPkg.NewUUIDV7()
		creatorID := uuidPkg.NewUUIDV7()

		users := map[uuidPkg.UUIDV7]userEntity.User{
			creatorID: {
				PublicID: creatorID,
				Username: "cashier",
				FullName: "Cashier User",
			},
		}

		src := trxEntity.Transactions{
			{
				PublicID:          id1,
				CreatedByPublicID: creatorID,
			},
			{
				PublicID: id2,
			},
		}

		got := TransactionsFromEntity(src, users)
		if length := len(got); length != 2 {
			t.Errorf("length = %d, want 2", length)
		}
		if got0 := got[0]; !got0.PublicID.Equal(id1.String()) ||
			got0.Creator == nil || got0.Creator.Username != "cashier" {
			t.Errorf("unexpected first item: %+v", got0)
		}
		if got1 := got[1]; !got1.PublicID.Equal(id2.String()) ||
			got1.Creator != nil || got1.Updater != nil {
			t.Errorf("unexpected second item: %+v", got1)
		}
	})
}
