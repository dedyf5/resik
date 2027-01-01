// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package user provides gRPC handlers for user authentication and session management.
package user

import (
	"context"

	userService "github.com/dedyf5/resik/core/user"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
	resPkg "github.com/dedyf5/resik/pkg/response"
	validatorUtil "github.com/dedyf5/resik/utils/validator"
)

// UserHandler implements the gRPC server for user authentication and session endpoints.
type UserHandler struct {
	log         *logCtx.Log
	validator   validatorUtil.IValidate
	userService userService.IService
	newCtx      func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status)
}

// New creates a UserHandler with the required logger, validator, and user service.
func New(log *logCtx.Log, validator validatorUtil.IValidate, userService userService.IService) *UserHandler {
	return &UserHandler{
		log:         log,
		validator:   validator,
		userService: userService,
		newCtx:      ctx.NewCtx,
	}
}

func (h *UserHandler) mustEmbedUnimplementedUserServiceServer() {}
