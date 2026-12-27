// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/dedyf5/resik/config"
	commonCore "github.com/dedyf5/resik/core/common"
	"github.com/dedyf5/resik/core/transaction/dto"
	mockTrx "github.com/dedyf5/resik/core/transaction/mock"
	reqTrxCore "github.com/dedyf5/resik/core/transaction/request"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	logCtx "github.com/dedyf5/resik/ctx/log"
	configEntity "github.com/dedyf5/resik/entities/config"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	"github.com/dedyf5/resik/entities/transaction"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	mockValidator "github.com/dedyf5/resik/utils/validator/mock"
	"go.uber.org/mock/gomock"
	"golang.org/x/text/language"
	"google.golang.org/grpc/codes"
)

func newVRS(ctrl *gomock.Controller) (validator *mockValidator.MockIValidate, resolver *mockIdentity.MockIdentityResolver, trxSvc *mockTrx.MockIService) {
	validator = mockValidator.NewMockIValidate(ctrl)
	resolver = mockIdentity.NewMockIdentityResolver(ctrl)
	trxSvc = mockTrx.NewMockIService(ctrl)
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

func TestTransactionHandler_BranchOmzetGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.BranchOmzetGet(context.Background(), &reqTrxCore.BranchOmzetGet{})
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
		if got, want := gotStatus.Code, http.StatusInternalServerError; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		res, err := h.BranchOmzetGet(context.Background(), &reqTrxCore.BranchOmzetGet{})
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
		if got, want := gotStatus.Code, http.StatusBadRequest; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when getting branch ID fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)

		branchPubID := uuidPkg.NewUUIDV7()
		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		req := &reqTrxCore.BranchOmzetGet{
			BranchId: branchPubID.String(),
		}
		res, err := h.BranchOmzetGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error when getting branch ID, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusUnauthorized; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when ToParam fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)

		branchID := uint64(1)
		branchPubID := uuidPkg.NewUUIDV7()
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
				gomock.Any(),
				branchPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), gomock.Any(), branchPubID).Return(branchID, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.BranchOmzetGet{
			BranchId:      branchPubID.String(),
			DatetimeStart: "invalid-datetime",
		}
		res, err := h.BranchOmzetGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected ToParam error, got nil")
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)

		branchID := uint64(1)
		branchPubID := uuidPkg.NewUUIDV7()
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
				gomock.Any(),
				branchPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), gomock.Any(), branchPubID).Return(branchID, nil)
		trxSvc.EXPECT().BranchOmzetGet(gomock.Any()).Return(nil, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.BranchOmzetGet{
			BranchId: branchPubID.String(),
		}
		res, err := h.BranchOmzetGet(context.Background(), req)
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
		if got, want := gotStatus.Code, http.StatusInternalServerError; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return branch omzet on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)

		branchID := uint64(1)
		branchPubID := uuidPkg.NewUUIDV7()
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		svcRes := &dto.BranchOmzet{
			Data: []transaction.BranchOmzet{
				{BranchPublicID: branchPubID},
			},
			Total: 1,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
				gomock.Any(),
				branchPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), gomock.Any(), branchPubID).Return(branchID, nil)
		trxSvc.EXPECT().BranchOmzetGet(gomock.Any()).Return(svcRes, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.BranchOmzetGet{
			BranchId: branchPubID.String(),
		}
		res, err := h.BranchOmzetGet(context.Background(), req)
		if err != nil {
			t.Fatalf("unexpected error: %+v", err)
		}
		if res == nil {
			t.Fatal("expected non-nil *BranchOmzetGetRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %v, want %v", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Errorf("Status.Message = %q, want %q", got, want)
		}
		if res.GetData() == nil {
			t.Fatal("expected non-nil Data, got nil")
		}
		if res.GetMeta() == nil {
			t.Fatal("expected non-nil Meta, got nil")
		}
	})
}
