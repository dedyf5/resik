// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package user

import (
	"context"

	commonCore "github.com/dedyf5/resik/core/common"
	reqUserCore "github.com/dedyf5/resik/core/user/request"
	resUserCore "github.com/dedyf5/resik/core/user/response"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/emptypb"
)

// LoginPost authenticates a user with the provided credentials and returns a signed token.
func (h *UserHandler) LoginPost(c context.Context, req *reqUserCore.LoginPost) (*UserCredentialRes, error) {
	ctx, err := h.newCtx(c, h.log)
	if err != nil {
		return nil, err
	}
	ctx.Log().Debug("LoginPost")

	if err := h.validator.Struct(req, ctx.Lang()); err != nil {
		return nil, err
	}

	token, err := h.userService.Auth(req.ToParam(ctx))
	if err != nil {
		return nil, err
	}

	return &UserCredentialRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: codes.OK.String(),
		},
		Data: &resUserCore.UserCredential{
			Username: req.GetUsername(),
			Token:    token,
		},
	}, nil
}

// TokenRefreshGet issues a fresh authentication token for the current user claims.
func (h *UserHandler) TokenRefreshGet(c context.Context, _ *emptypb.Empty) (*UserCredentialRes, error) {
	ctx, err := h.newCtx(c, h.log)
	if err != nil {
		return nil, err
	}
	ctx.Log().Debug("TokenRefreshGet")

	token, err := h.userService.AuthTokenGenerate(ctx, ctx.UserClaims().UserID(), ctx.UserClaims().UserPublicID(), ctx.UserClaims().Username())
	if err != nil {
		return nil, err
	}

	return &UserCredentialRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: codes.OK.String(),
		},
		Data: &resUserCore.UserCredential{
			Username: ctx.UserClaims().Username(),
			Token:    token,
		},
	}, nil
}
