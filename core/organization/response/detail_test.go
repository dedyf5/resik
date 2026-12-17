// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"testing"
	"time"

	dtoOrganization "github.com/dedyf5/resik/core/organization/dto"
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestOrganizationDetailFromDTO(t *testing.T) {
	t.Run("Return nil when src is nil", func(t *testing.T) {
		if got := OrganizationDetailFromDTO(nil); got != nil {
			t.Errorf("OrganizationDetailFromDTO(nil) = %+v, want nil", got)
		}
	})

	t.Run("Map organization detail fields with nil Creator and Updater", func(t *testing.T) {
		pubID := uuidPkg.NewUUIDV7()
		createdAt := time.Date(2026, 5, 10, 8, 30, 0, 0, time.UTC)
		updatedAt := time.Date(2026, 5, 11, 9, 45, 0, 0, time.UTC)
		desc := "Main regional office"

		src := &dtoOrganization.Organization{
			PublicID:    pubID,
			Name:        "Resik HD",
			Description: &desc,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
			Creator:     nil,
			Updater:     nil,
		}

		got := OrganizationDetailFromDTO(src)
		if got == nil {
			t.Fatal("expected non-nil OrganizationDetail, got nil")
		}
		if !pubID.Equal(got.GetId()) {
			t.Errorf("Id = %q, want %q", got.GetId(), pubID.String32())
		}
		if got.GetName() != src.Name {
			t.Errorf("Name = %q, want %q", got.GetName(), src.Name)
		}
		if got.GetDescription() != *src.Description {
			t.Errorf("Description = %q, want %q", got.GetDescription(), *src.Description)
		}
		if createdAtStr := src.CreatedAt.Format(time.RFC3339); got.GetCreatedAt() != createdAtStr {
			t.Errorf("CreatedAt = %q, want %q", got.GetCreatedAt(), createdAtStr)
		}
		if updatedAtStr := src.UpdatedAt.Format(time.RFC3339); got.GetUpdatedAt() != updatedAtStr {
			t.Errorf("UpdatedAt = %q, want %q", got.GetUpdatedAt(), updatedAtStr)
		}
		if got.GetCreator() != nil {
			t.Errorf("Creator = %+v, want nil", got.GetCreator())
		}
		if got.GetUpdater() != nil {
			t.Errorf("Updater = %+v, want nil", got.GetUpdater())
		}
	})

	t.Run("Map Creator and Updater when present", func(t *testing.T) {
		pubID := uuidPkg.NewUUIDV7()
		creatorID := uuidPkg.NewUUIDV7()
		updaterID := uuidPkg.NewUUIDV7()
		now := time.Now().UTC()

		src := &dtoOrganization.Organization{
			PublicID:  pubID,
			Name:      "Beta HD",
			CreatedAt: now,
			UpdatedAt: now,
			Creator: &userEntity.User{
				PublicID: creatorID,
				Username: "creator",
				FullName: "Creator User",
			},
			Updater: &userEntity.User{
				PublicID: updaterID,
				Username: "updater",
				FullName: "Updater User",
			},
		}

		got := OrganizationDetailFromDTO(src)
		if got == nil {
			t.Fatal("expected non-nil OrganizationDetail, got nil")
		}
		if creator := got.GetCreator(); creator == nil || !creatorID.Equal(creator.GetId()) || creator.GetUsername() != "creator" || creator.GetFullName() != "Creator User" {
			t.Errorf("unexpected Creator: %+v", got.GetCreator())
		}
		if updater := got.GetUpdater(); updater == nil || !updaterID.Equal(updater.GetId()) || updater.GetUsername() != "updater" || updater.GetFullName() != "Updater User" {
			t.Errorf("unexpected Updater: %+v", got.GetUpdater())
		}
	})
}
