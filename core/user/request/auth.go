// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"github.com/dedyf5/resik/ctx"
	userParam "github.com/dedyf5/resik/entities/user/param"
)

// ToParam converts a LoginPost request payload into an authentication parameter struct
// populated with the request context and credentials.
func (l *LoginPost) ToParam(c *ctx.Ctx) userParam.Auth {
	return userParam.Auth{
		Ctx:      c,
		Username: l.GetUsername(),
		Password: l.GetPassword(),
	}
}
