// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package user defines the service contract and mock generation directives for user authentication
// and access token generation.
package user

import (
	"github.com/dedyf5/resik/ctx"
	paramUser "github.com/dedyf5/resik/entities/user/param"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

//go:generate mockgen -source user.go -package mock -destination ./mock/user.go

// IService defines the business operations for authenticating users and generating signed
// JWT access tokens.
type IService interface {
	Auth(param paramUser.Auth) (token string, err *resPkg.Status)
	AuthTokenGenerate(ctx *ctx.Ctx, userID uint64, userPublicID uuidPkg.UUIDV7, username string) (token string, err *resPkg.Status)
}
