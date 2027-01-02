// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package general provides REST handlers for application endpoints.
package general

import (
	"context"
	"net/http"

	echoFW "github.com/dedyf5/resik/app/rest/fw/echo"
	"github.com/dedyf5/resik/config"
	resAppCore "github.com/dedyf5/resik/core/app/response"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/lang/term"
	logCtx "github.com/dedyf5/resik/ctx/log"
	commonEntity "github.com/dedyf5/resik/entities/common"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"github.com/labstack/echo/v5"
)

// Handler handles general REST endpoints such as application metadata and home info.
type Handler struct {
	config config.Config
	log    *logCtx.Log
	fw     echoFW.IEcho
	newCtx func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status)
}

// New creates a Handler with the required configuration, logger, and Echo framework wrapper.
func New(config config.Config, log *logCtx.Log, fw echoFW.IEcho) *Handler {
	return &Handler{
		config: config,
		log:    log,
		fw:     fw,
		newCtx: ctx.NewCtx,
	}
}

// Home returns application metadata and a localized welcome response.
//
// @Summary Get Home
// @Description App info
// @Tags home
// @Accept json
// @Produce json
// @Param       parameter query commonEntity.Request true "Query Param"
// @Success		200	{object}	resPkg.ResponseSuccess{data=resAppCore.App}
// @Failure     400 {object}	resPkg.ResponseBadRequest
// @Failure     429 {object}	resPkg.ResponseErrorWithoutDetails
// @Failure     500 {object}	resPkg.ResponseErrorWithoutDetails
// @Router		/ [get]
func (h *Handler) Home(echoCtx *echo.Context) error {
	ctx, err := h.newCtx(echoCtx.Request().Context(), h.log)
	if err != nil {
		return err
	}

	var payload commonEntity.Request

	if err := h.fw.StructValidator(echoCtx, &payload); err != nil {
		return err
	}

	msg := term.HomeMessage.Localize(
		ctx.Lang().Localizer,
		h.config.App.Name(),
		h.config.App.Version(),
		h.config.Module.Name,
		h.config.Module.Type.String(),
	)

	return resPkg.NewStatusSuccess(
		http.StatusOK,
		msg,
		resAppCore.AppMap(ctx, h.config, &payload),
	)
}
