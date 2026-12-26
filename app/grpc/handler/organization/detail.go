// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package organization

import (
	"context"
	"net/http"

	commonCore "github.com/dedyf5/resik/core/common"
	reqOrganizationCore "github.com/dedyf5/resik/core/organization/request"
	resOrganizationCore "github.com/dedyf5/resik/core/organization/response"
	"github.com/dedyf5/resik/ctx/lang/term"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"google.golang.org/grpc/codes"
)

// OrganizationDetailGet validates the request, authorizes access to the requested organization,
// and returns its detailed information. It returns HTTP 404 Not Found when the organization
// does not exist.
func (h *OrganizationHandler) OrganizationDetailGet(c context.Context, req *reqOrganizationCore.OrganizationDetailGet) (*OrganizationDetailGetRes, error) {
	ctx, err := h.newCtx(c, h.log)
	if err != nil {
		return nil, err
	}
	ctx.Log().Debug("OrganizationDetailGet")

	if err := h.validator.Struct(req, ctx.Lang()); err != nil {
		return nil, err
	}

	organizationID, _, err := ctx.GetOrganizationID(h.resolver, req.GetId(), permisEntity.PERMISSION_CODE_ORG_READ)
	if err != nil {
		return nil, err
	}

	organization, err := h.organizationService.OrganizationGetByID(ctx, organizationID)
	if err != nil {
		return nil, err
	}

	if organization == nil {
		localizer := ctx.Lang().Localizer
		return nil, resPkg.NewStatusMessage(
			http.StatusNotFound,
			term.NotFoundVal.Localize(localizer, term.Organization.Localize(localizer)),
			nil,
		)
	}

	return &OrganizationDetailGetRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: codes.OK.String(),
		},
		Data: resOrganizationCore.OrganizationDetailFromDTO(organization),
	}, nil
}
