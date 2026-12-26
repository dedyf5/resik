// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package organization implements the gRPC handlers for organization service endpoints.
package organization

import (
	"context"

	organizationService "github.com/dedyf5/resik/core/organization"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
	"github.com/dedyf5/resik/internal/identity"
	resPkg "github.com/dedyf5/resik/pkg/response"
	validatorUtil "github.com/dedyf5/resik/utils/validator"
)

// OrganizationHandler handles incoming gRPC requests for the organization service using
// the configured logger, validator, identity resolver, and organization service.
type OrganizationHandler struct {
	log                 *logCtx.Log
	validator           validatorUtil.IValidate
	resolver            identity.IdentityResolver
	organizationService organizationService.IService
	newCtx              func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status)
}

// New creates a new OrganizationHandler configured with the given logger, validator,
// identity resolver, and organization service.
func New(log *logCtx.Log, validator validatorUtil.IValidate, resolver identity.IdentityResolver, organizationService organizationService.IService) *OrganizationHandler {
	return &OrganizationHandler{
		log:                 log,
		validator:           validator,
		resolver:            resolver,
		organizationService: organizationService,
		newCtx:              ctx.NewCtx,
	}
}

func (h *OrganizationHandler) mustEmbedUnimplementedOrganizationServiceServer() {}
