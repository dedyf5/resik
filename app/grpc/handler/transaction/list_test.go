// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/dedyf5/resik/config"
	commonCore "github.com/dedyf5/resik/core/common"
	"github.com/dedyf5/resik/core/transaction/dto"
	reqTrxCore "github.com/dedyf5/resik/core/transaction/request"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	logCtx "github.com/dedyf5/resik/ctx/log"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
)

func TestTransactionHandler_TransactionListGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.TransactionListGet(context.Background(), &reqTrxCore.TransactionListGet{})
		if res != nil {
			t.Errorf("expect nil response, got %+v", res)
		}
		if err == nil {
			t.Error("expect error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Errorf("err = %T, want *resPkg.Status", err)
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
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionListGet(context.Background(), &reqTrxCore.TransactionListGet{})
		if res != nil {
			t.Errorf("expect nil response, got %+v", res)
		}
		if err == nil {
			t.Error("expect error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Errorf("err = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusBadRequest; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when ToParam fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return(nil, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		res, err := h.TransactionListGet(context.Background(), &reqTrxCore.TransactionListGet{})
		if res != nil {
			t.Errorf("expect nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expect ToParam error, got nil")
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		branchPubIDs := []uuidPkg.UUIDV7{uuidPkg.NewUUIDV7()}
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return(branchPubIDs, nil)
		trxSvc.EXPECT().TransactionsGet(gomock.Any()).Return(nil, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionListGet(context.Background(), &reqTrxCore.TransactionListGet{})
		if res != nil {
			t.Errorf("expect nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expect service error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return transaction list on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		branchPubIDs := []uuidPkg.UUIDV7{uuidPkg.NewUUIDV7()}
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}
		svcRes := &dto.TransactionsResult{
			Total: 0,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return(branchPubIDs, nil)
		trxSvc.EXPECT().TransactionsGet(gomock.Any()).Return(svcRes, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionListGet(context.Background(), &reqTrxCore.TransactionListGet{})
		if err != nil {
			t.Fatalf("expect nil error, got %v", err)
		}
		if res == nil {
			t.Fatal("expect non-nil TransactionListGetRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %v, want %v", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Errorf("Status.Message = %q, want %q", got, want)
		}
		if res.GetMeta() == nil {
			t.Error("expected non-nil Meta, got nil")
		}
	})
}
