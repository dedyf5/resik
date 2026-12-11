// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package common

import (
	userEntity "github.com/dedyf5/resik/entities/user"
)

// UserFromUserEntity maps a user entity into a common User protobuf message,
// or returns nil if src is nil.
func UserFromUserEntity(src *userEntity.User) *User {
	if src == nil {
		return nil
	}

	return &User{
		Id:       src.PublicID.String32(),
		FullName: src.FullName,
		Username: src.Username,
	}
}
