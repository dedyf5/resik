// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package service

import (
	"net/http"

	"github.com/dedyf5/resik/ctx"
	jwtCtx "github.com/dedyf5/resik/ctx/jwt"
	"github.com/dedyf5/resik/ctx/lang/term"
	paramUser "github.com/dedyf5/resik/entities/user/param"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

// Auth authenticates a user by username and password, returning a signed JWT access token
// on success or HTTP 401 Unauthorized on when the credentials are invalid.
func (s *Service) Auth(param paramUser.Auth) (token string, err *resPkg.Status) {
	user, err := s.userRepo.UserByUsername(param.Ctx, param.Username)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", resPkg.NewStatusMessage(
			http.StatusUnauthorized,
			term.IncorrectUsernameOrPassword.Localize(param.Ctx.Lang().Localizer),
			nil,
		)
	}

	if ok, err := s.hasher.Compare(param.Password, user.Password); !ok || err != nil {
		return "", resPkg.NewStatusMessage(
			http.StatusUnauthorized,
			term.IncorrectUsernameOrPassword.Localize(param.Ctx.Lang().Localizer),
			err,
		)
	}

	return s.AuthTokenGenerate(param.Ctx, user.ID, user.PublicID, user.Username)
}

// AuthTokenGenerate creates a signed JWT access token for the specified user identity using
// the configured module and authentication settings.
func (s *Service) AuthTokenGenerate(ctx *ctx.Ctx, userID uint64, userPublicID uuidPkg.UUIDV7, username string) (token string, err *resPkg.Status) {
	user := jwtCtx.User{
		ID:       userID,
		PublicID: userPublicID,
		Username: username,
	}

	token, err = jwtCtx.AuthTokenGenerate(
		s.config.Module,
		s.config.Auth,
		user,
	)
	return
}
