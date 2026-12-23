// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package general

import (
	"context"

	resAppCore "github.com/dedyf5/resik/core/app/response"
	commonCore "github.com/dedyf5/resik/core/common"
	"github.com/dedyf5/resik/ctx/lang/term"
	"github.com/dedyf5/resik/entities/common"
	"google.golang.org/grpc/codes"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

// Home returns a localized greeting status along with application and module metadata.
func (h *GeneralHandler) Home(c context.Context, _ *emptypb.Empty) (*HomeRes, error) {
	ctx, err := h.newCtx(c, h.log)
	if err != nil {
		return nil, err
	}

	req := common.Request{}

	return &HomeRes{
		Status: &commonCore.Status{
			Code: commonCore.StatusCodePlus(codes.OK),
			Message: term.HomeMessage.Localize(
				ctx.Lang().Localizer,
				h.config.App.Name(),
				h.config.App.Version(),
				h.config.Module.Name,
				h.config.Module.Type.String(),
			),
		},
		Data: resAppCore.AppMap(ctx, h.config, &req),
	}, nil
}
