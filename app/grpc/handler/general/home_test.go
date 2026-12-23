// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package general

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/dedyf5/resik/config"
	commonCore "github.com/dedyf5/resik/core/common"
	"github.com/dedyf5/resik/ctx"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	logCtx "github.com/dedyf5/resik/ctx/log"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"golang.org/x/text/language"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestGeneralHandler_Home(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		wantErr := resPkg.NewStatusMessage(http.StatusInternalServerError, "ctx init failed", nil)

		h := New(config.Config{}, &logCtx.Log{})
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.Home(context.Background(), &emptypb.Empty{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return localized home response on success", func(t *testing.T) {
		h := New(config.Config{}, &logCtx.Log{})
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			c = context.WithValue(
				c,
				langCtx.ContextKey,
				langCtx.NewLangLocaleDir(
					language.English,
					&language.Indonesian,
					"id",
					fmt.Sprintf("%s%s", "../../../../", langCtx.LocaleDir),
				),
			)

			return ctx.NewCtx(c, log)
		}

		res, err := h.Home(context.Background(), &emptypb.Empty{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res == nil {
			t.Fatalf("expected non-nil HomeRes, got nil")
		}
		if res.GetStatus() == nil {
			t.Fatalf("expected non-nil Status, got nil")
		}
		if gotCode, wantCode := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); gotCode != wantCode {
			t.Errorf("status code = %v, want %v", gotCode, wantCode)
		}
		if res.GetStatus().GetMessage() == "" {
			t.Errorf("expected non-empty Status.Message, got empty")
		}
		if res.GetData() == nil {
			t.Fatalf("expected non-nil Data, got nil")
		}
	})
}
