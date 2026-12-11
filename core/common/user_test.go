// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package common

import (
	"testing"

	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestUserFromUserEntity(t *testing.T) {
	t.Run("Return nil when src is nil", func(t *testing.T) {
		if got := UserFromUserEntity(nil); got != nil {
			t.Errorf("UserFromUserEntity(nil) = %+v; want nil", got)
		}
	})

	t.Run("Map user entity fields to common User", func(t *testing.T) {
		pubID := uuidPkg.NewUUIDV7()
		src := userEntity.User{
			PublicID: pubID,
			FullName: "Budi Santoso",
			Username: "budisantoso",
		}

		got := UserFromUserEntity(&src)
		if got == nil {
			t.Fatal("expected non-nil User, got nil")
		}
		if !pubID.Equal(got.GetId()) {
			t.Errorf("Id = %q, want %q", got.GetId(), pubID.String32())
		}
		if got.GetFullName() != src.FullName {
			t.Errorf("FullName = %q, want %q", got.GetFullName(), src.FullName)
		}
		if got.GetUsername() != src.Username {
			t.Errorf("Username = %q, want %q", got.GetUsername(), src.Username)
		}
	})
}
