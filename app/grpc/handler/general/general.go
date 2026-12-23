// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package general implements the gRPC handlers for general service endpoints.
package general

import (
	"context"

	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
	resPkg "github.com/dedyf5/resik/pkg/response"
)

// GeneralHandler handles incoming gRPC requests for the general service using the application
// configuration and request logger.
type GeneralHandler struct {
	config config.Config
	log    *logCtx.Log
	newCtx func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status)
}

// New creates a new GeneralHandler configured with the given config and logger.
func New(config config.Config, log *logCtx.Log) *GeneralHandler {
	return &GeneralHandler{
		log:    log,
		config: config,
		newCtx: ctx.NewCtx,
	}
}

func (h *GeneralHandler) mustEmbedUnimplementedGeneralServiceServer() {}
