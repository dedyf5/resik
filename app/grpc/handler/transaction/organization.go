// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"context"

	commonCore "github.com/dedyf5/resik/core/common"
	reqTrxCore "github.com/dedyf5/resik/core/transaction/request"
	resTrxCore "github.com/dedyf5/resik/core/transaction/response"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"google.golang.org/grpc/codes"
)

// OrganizationOmzetGet validates the request, authorizes organization read access, resolves
// query parameters, and returns paginated revenue (omzet) data for an organization.
func (h *TransactionHandler) OrganizationOmzetGet(c context.Context, req *reqTrxCore.OrganizationOmzetGet) (*OrganizationOmzetGetRes, error) {
	ctx, err := h.newCtx(c, h.log)
	if err != nil {
		return nil, err
	}
	ctx.Log().Debug("OrganizationOmzetGet")

	if err := h.validator.Struct(req, ctx.Lang()); err != nil {
		return nil, err
	}

	_, organizationPublicID, err := ctx.GetOrganizationID(h.resolver, req.GetOrganizationId(), permisEntity.PERMISSION_CODE_TRX_READ)
	if err != nil {
		return nil, err
	}

	param, err := req.ToParam(ctx, organizationPublicID)
	if err != nil {
		return nil, err
	}

	res, err := h.trxService.OrganizationOmzetGet(param)
	if err != nil {
		return nil, err
	}

	return &OrganizationOmzetGetRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: codes.OK.String(),
		},
		Data: resTrxCore.OrganizationOmzetFromEntity(res.Data),
		Meta: resPkg.ResponseMetaSetup(
			res.Total,
			param.Filter.Raw().LimitOrDefault(),
			param.Filter.Raw().PageOrDefault(),
		),
	}, nil
}
