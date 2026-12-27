// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"context"
	"net/http"

	commonCore "github.com/dedyf5/resik/core/common"
	reqTrxCore "github.com/dedyf5/resik/core/transaction/request"
	resTrxCore "github.com/dedyf5/resik/core/transaction/response"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/lang/term"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"google.golang.org/grpc/codes"
)

// TransactionDetailGet validates the request, authorizes transaction read access, and returns
// the detailed information of a transaction. It returns an error when the transaction
// does not exist.
func (h *TransactionHandler) TransactionDetailGet(c context.Context, req *reqTrxCore.Id) (*TransactionDetailRes, error) {
	ctx, err := ctx.NewCtx(c, h.log)
	if err != nil {
		return nil, err
	}
	ctx.Log().Debug("TransactionDetailGet")

	if err := h.validator.Struct(req, ctx.Lang()); err != nil {
		return nil, err
	}

	param, err := req.ToParam(ctx, h.resolver, permisEntity.PERMISSION_CODE_TRX_READ)
	if err != nil {
		return nil, err
	}

	tx, err := h.trxService.TransactionGetByPublicID(param)
	if err != nil {
		return nil, err
	}

	if tx == nil {
		localizer := ctx.Lang().Localizer
		return nil, resPkg.NewStatusMessage(
			http.StatusNotFound,
			term.NotFoundVal.Localize(localizer, term.Transaction.Localize(localizer)),
			nil,
		)
	}

	return &TransactionDetailRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: codes.OK.String(),
		},
		Data: resTrxCore.TransactionDetailFromDTO(tx),
	}, nil
}
