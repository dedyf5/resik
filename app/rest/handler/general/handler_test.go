// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package general

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	mockEcho "github.com/dedyf5/resik/app/rest/fw/echo/mock"
	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	logCtx "github.com/dedyf5/resik/ctx/log"
	configEntity "github.com/dedyf5/resik/entities/config"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"github.com/labstack/echo/v5"
	"go.uber.org/mock/gomock"
	"golang.org/x/text/language"
)

func newEchoFW(ctrl *gomock.Controller) (echoCtx *echo.Context, fw *mockEcho.MockIEcho) {
	e := echo.New()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	echoCtx = e.NewContext(req, rec)

	fw = mockEcho.NewMockIEcho(ctrl)

	return
}

func newLogger() *logCtx.Log {
	moduleConfig := configEntity.Module{
		Name:        "REST",
		NameKey:     "rest",
		LangDefault: language.English,
		Host:        "0.0.0.0",
		Port:        8081,
	}

	return logCtx.Get(configEntity.Log{}, moduleConfig)
}

func newCtx(t *testing.T, c context.Context, log *logCtx.Log, claims *jwt.AuthClaims) *ctx.Ctx {
	t.Helper()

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

	if claims != nil {
		c = context.WithValue(c, jwt.AuthClaimsKey, claims)
	}

	testCtx, statusErr := ctx.NewCtx(c, log)
	if statusErr != nil {
		t.Fatalf("failed to create test ctx: %v", statusErr)
	}

	return testCtx
}

func TestHandler_Home(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), fw)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		err := h.Home(echoCtx)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(config.Config{}, newLogger(), fw)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		err := h.Home(echoCtx)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return home response on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(ctrl)

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(nil)

		h := New(config.Config{}, newLogger(), fw)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		err := h.Home(echoCtx)
		if err == nil {
			t.Errorf("expected non-nil *res.Status, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("res type = %T, want *resPkg.Status", gotStatus)
		}
		if got, want := gotStatus.Code, http.StatusOK; got != want {
			t.Fatalf("code = %d, want %d", got, want)
		}
		if gotStatus.Message == "" {
			t.Error("expected non-empty status message")
		}
		if gotStatus.Data == nil {
			t.Error("expected non-nil status data")
		}
	})
}
