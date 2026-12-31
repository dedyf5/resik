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

// BranchOmzetGet validates the request, authorizes branch read access, resolves query parameters,
// and returns paginated revenue (omzet) data for a branch.
func (h *TransactionHandler) BranchOmzetGet(c context.Context, req *reqTrxCore.BranchOmzetGet) (*BranchOmzetGetRes, error) {
	ctx, err := h.newCtx(c, h.log)
	if err != nil {
		return nil, err
	}
	ctx.Log().Debug("BranchOmzetGet")

	if err := h.validator.Struct(req, ctx.Lang()); err != nil {
		return nil, err
	}

	_, branchPublicID, err := ctx.GetBranchID(h.resolver, req.GetBranchId(), permisEntity.PERMISSION_CODE_TRX_READ)
	if err != nil {
		return nil, err
	}

	param, err := req.ToParam(ctx, branchPublicID)
	if err != nil {
		return nil, err
	}

	res, err := h.trxService.BranchOmzetGet(param)
	if err != nil {
		return nil, err
	}

	return &BranchOmzetGetRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: codes.OK.String(),
		},
		Data: resTrxCore.BranchOmzetFromEntity(res.Data),
		Meta: resPkg.ResponseMetaSetup(
			res.Total,
			param.Filter.Raw().LimitOrDefault(),
			param.Filter.Raw().PageOrDefault(),
		),
	}, nil
}
