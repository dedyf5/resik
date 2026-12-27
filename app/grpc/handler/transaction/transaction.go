// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package transaction implements the gRPC handlers for transaction service endpoints.
package transaction

import (
	"context"

	"github.com/dedyf5/resik/config"
	trxService "github.com/dedyf5/resik/core/transaction"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
	"github.com/dedyf5/resik/internal/identity"
	resPkg "github.com/dedyf5/resik/pkg/response"
	validatorUtil "github.com/dedyf5/resik/utils/validator"
)

// TransactionHandler handles incoming gRPC requests for the transaction service using
// the configured application settings, logger, validator, identity resolver, and
// transaction service
type TransactionHandler struct {
	config     config.Config
	log        *logCtx.Log
	validator  validatorUtil.IValidate
	resolver   identity.IdentityResolver
	trxService trxService.IService
	newCtx     func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status)
}

// New creates a new TransactionHandler configured with the given application config, logger,
// validator, identity resolver, and transaction service.
func New(config config.Config, log *logCtx.Log, validator validatorUtil.IValidate, resolver identity.IdentityResolver, trxService trxService.IService) *TransactionHandler {
	return &TransactionHandler{
		config:     config,
		log:        log,
		validator:  validator,
		resolver:   resolver,
		trxService: trxService,
		newCtx:     ctx.NewCtx,
	}
}

func (h *TransactionHandler) mustEmbedUnimplementedTransactionServiceServer() {}
