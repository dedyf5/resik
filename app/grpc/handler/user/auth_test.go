// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package user

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	commonCore "github.com/dedyf5/resik/core/common"
	mockUser "github.com/dedyf5/resik/core/user/mock"
	reqUserCore "github.com/dedyf5/resik/core/user/request"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	logCtx "github.com/dedyf5/resik/ctx/log"
	configEntity "github.com/dedyf5/resik/entities/config"
	resPkg "github.com/dedyf5/resik/pkg/response"
	mockValidator "github.com/dedyf5/resik/utils/validator/mock"
	"go.uber.org/mock/gomock"
	"golang.org/x/text/language"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	budiUsername = "budi"
)

func newUserDeps(ctrl *gomock.Controller) (validator *mockValidator.MockIValidate, userSvc *mockUser.MockIService) {
	validator = mockValidator.NewMockIValidate(ctrl)
	userSvc = mockUser.NewMockIService(ctrl)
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

func TestUserHandler_LoginPost(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.LoginPost(context.Background(), &reqUserCore.LoginPost{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected non-nil error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, wantErr.Code; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.LoginPost(context.Background(), &reqUserCore.LoginPost{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected non-nil error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, wantErr.Code; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusUnauthorized)
		claims := &jwt.AuthClaims{
			User: jwt.User{
				ID:       1,
				Username: budiUsername,
			},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		userSvc.EXPECT().Auth(gomock.Any()).Return("", wantErr)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqUserCore.LoginPost{
			Username: budiUsername,
			Password: "secret",
		}
		res, err := h.LoginPost(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected service error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return credentials on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantToken := "signed-jwt-token" // #nosec G101
		claims := &jwt.AuthClaims{
			User: jwt.User{
				ID:       1,
				Username: budiUsername,
			},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		userSvc.EXPECT().Auth(gomock.Any()).Return(wantToken, nil)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqUserCore.LoginPost{
			Username: budiUsername,
			Password: "secret",
		}
		res, err := h.LoginPost(context.Background(), req)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if res == nil {
			t.Errorf("expected non-nil UserCredentialRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %v, want %v", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Errorf("Status.Message = %q, want %q", got, want)
		}
		if got, want := res.GetData().GetUsername(), claims.User.Username; got != want {
			t.Errorf("Data.Username = %q, want %q", got, want)
		}
		if got, want := res.GetData().GetToken(), wantToken; got != want {
			t.Errorf("Data.Token = %q, want %q", got, want)
		}
	})
}

func TestUserHandler_TokenRefreshGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.TokenRefreshGet(context.Background(), &emptypb.Empty{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected non-nil error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, wantErr.Code; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)
		claims := &jwt.AuthClaims{
			User: jwt.User{
				ID:       1,
				Username: budiUsername,
			},
		}

		userSvc.EXPECT().
			AuthTokenGenerate(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return("", wantErr)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TokenRefreshGet(context.Background(), &emptypb.Empty{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected service error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return credentials on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, userSvc := newUserDeps(ctrl)
		wantToken := "refreshed-jwt-token" // #nosec G101
		claims := &jwt.AuthClaims{
			User: jwt.User{
				ID:       1,
				Username: budiUsername,
			},
		}

		userSvc.EXPECT().
			AuthTokenGenerate(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(wantToken, nil)

		h := New(newLogger(), validator, userSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TokenRefreshGet(context.Background(), &emptypb.Empty{})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if res == nil {
			t.Errorf("expected non-nil UserCredentialRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %v, want %v", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Errorf("Status.Message = %q, want %q", got, want)
		}
		if got, want := res.GetData().GetUsername(), claims.User.Username; got != want {
			t.Errorf("Data.Username = %q, want %q", got, want)
		}
		if got, want := res.GetData().GetToken(), wantToken; got != want {
			t.Errorf("Data.Token = %q, want %q", got, want)
		}
	})
}
