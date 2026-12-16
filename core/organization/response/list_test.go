// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"testing"
	"time"

	dtoOrganization "github.com/dedyf5/resik/core/organization/dto"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

const (
	alphaHD = "Alpha HD"
	betaHD  = "Beta HD"
)

func TestOrganizationListFromDTO(t *testing.T) {
	t.Run("Return empty slice when input is empty", func(t *testing.T) {
		src := &dtoOrganization.Organizations{}

		got := OrganizationListFromDTO(src)
		if length := len(got); length != 0 {
			t.Errorf("length %d, want 0", length)
		}
	})

	t.Run("Map multiple organization DTOs with RFC3339 timestamps", func(t *testing.T) {
		id1 := uuidPkg.NewUUIDV7()
		id2 := uuidPkg.NewUUIDV7()
		created1 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
		updated1 := time.Date(2026, 6, 2, 11, 30, 0, 0, time.UTC)
		created2 := time.Date(2026, 7, 3, 14, 15, 0, 0, time.UTC)
		updated2 := time.Date(2026, 7, 4, 16, 45, 0, 0, time.UTC)

		src := &dtoOrganization.Organizations{
			{
				PublicID:  id1,
				Name:      alphaHD,
				CreatedAt: created1,
				UpdatedAt: updated1,
			},
			{
				PublicID:  id2,
				Name:      betaHD,
				CreatedAt: created2,
				UpdatedAt: updated2,
			},
		}

		got := OrganizationListFromDTO(src)
		if length := len(got); length != 2 {
			t.Fatalf("length = %d, want 2", length)
		}

		if got0, created1Str, updated1Str := got[0], created1.Format(time.RFC3339), updated1.Format(time.RFC3339); !id1.Equal(got0.GetId()) ||
			got0.GetName() != alphaHD ||
			got0.GetCreatedAt() != created1Str ||
			got0.GetUpdatedAt() != updated1Str {
			t.Errorf("got[0] = %v, want Id=%q Name=%q CreatedAt=%q UpdatedAt=%q", got0, id1.String32(),
				alphaHD, created1Str, updated1Str)
		}

		if got1, created2Str, updated2Str := got[1], created2.Format(time.RFC3339), updated2.Format(time.RFC3339); !id2.Equal(got1.GetId()) ||
			got1.GetName() != betaHD ||
			got1.GetCreatedAt() != created2Str ||
			got1.GetUpdatedAt() != updated2Str {
			t.Errorf("got[1] = %v, want Id=%q Name=%q CreatedAt=%q UpdatedAt=%q", got1, id2.String32(),
				betaHD, created2Str, updated2Str)
		}
	})
}
