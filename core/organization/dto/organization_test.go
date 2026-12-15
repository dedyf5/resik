// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package dto

import (
	"testing"

	orgEntity "github.com/dedyf5/resik/entities/organization"
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestOrganizationFromEntity(t *testing.T) {
	t.Run("Set Creator and Updater to nil when not found in users map", func(t *testing.T) {
		orgID := uuidPkg.NewUUIDV7()
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()

		src := orgEntity.Organization{
			PublicID:          orgID,
			CreatedByPublicID: creatorID,
			UpdatedByPublicID: updaterID,
		}

		got := OrganizationFromEntity(src, map[uuidPkg.UUIDV7]userEntity.User{})
		if got.PublicID != orgID {
			t.Errorf("PublicID = %v, want %v", got.PublicID, orgID)
		}
		if got.Creator != nil {
			t.Errorf("Creator = %+v, want nil", got.Creator)
		}
		if got.Updater != nil {
			t.Errorf("Updater = %+v, want nil", got.Updater)
		}
	})

	t.Run("Populate Creator and Updater when matching public IDs exist in users map", func(t *testing.T) {
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()

		creatorUser := userEntity.User{
			PublicID: creatorID,
			Username: "creator_user",
			FullName: "Creator Name",
		}
		updaterUser := userEntity.User{
			PublicID: updaterID,
			Username: "updater_user",
			FullName: "Updater Name",
		}

		users := map[uuidPkg.UUIDV7]userEntity.User{
			creatorID: creatorUser,
			updaterID: updaterUser,
		}

		src := orgEntity.Organization{
			CreatedByPublicID: creatorID,
			UpdatedByPublicID: updaterID,
		}

		got := OrganizationFromEntity(src, users)
		if got.Creator == nil {
			t.Fatal("expected non-nil Creator, got nil")
		}
		if creator := got.Creator; creator.Username != creatorUser.Username || creator.FullName != creatorUser.FullName {
			t.Errorf("Creator = %+v, want %+v", creator, creatorUser)
		}

		if got.Updater == nil {
			t.Fatal("expected non-nil Updater, got nil")
		}
		if updater := got.Updater; updater.Username != updaterUser.Username || updater.FullName != updaterUser.FullName {
			t.Errorf("Updater = %+v, want %+v", updater, updaterUser)
		}
	})
}

func TestOrganizationsFromEntity(t *testing.T) {
	t.Run("Return non-nil empty slice when input is nil or empty", func(t *testing.T) {
		got := OrganizationsFromEntity(nil, nil)
		if got == nil {
			t.Fatal("expected non-nil empty Organizations slice, got nil")
		}
		if length := len(got); length != 0 {
			t.Errorf("length = %d, want 0", length)
		}
	})

	t.Run("Map multiple organization entities with resolved users", func(t *testing.T) {
		id1 := uuidPkg.NewUUIDV7()
		id2 := uuidPkg.NewUUIDV7()
		creatorID := uuidPkg.NewUUIDV7()

		users := map[uuidPkg.UUIDV7]userEntity.User{
			creatorID: {
				PublicID: creatorID,
				Username: "admin",
			},
		}

		src := orgEntity.Organizations{
			{
				PublicID:          id1,
				CreatedByPublicID: creatorID,
			},
			{
				PublicID: id2,
			},
		}

		got := OrganizationsFromEntity(src, users)
		if length := len(got); length != 2 {
			t.Fatalf("length = %d, want 2", length)
		}
		if org1 := got[0]; org1.PublicID != id1 || org1.Creator == nil || org1.Creator.Username != "admin" {
			t.Errorf("unexpected first item: %+v", org1)
		}
		if org2 := got[1]; org2.PublicID != id2 || org2.Creator != nil {
			t.Errorf("unexpected second item: %+v", org2)
		}
	})
}
