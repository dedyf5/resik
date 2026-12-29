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

func TestTransactionHandler_TransactionDetailGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.TransactionDetailGet(context.Background(), &reqTrxCore.Id{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err = %T, want *resPkg.Status", err)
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

		res, err := h.TransactionDetailGet(context.Background(), &reqTrxCore.Id{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusBadRequest; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when ToParam fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		req := &reqTrxCore.Id{Id: "invalid-id"}
		res, err := h.TransactionDetailGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected ToParam error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusBadRequest; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		trxPubID := uuidPkg.NewUUIDV7()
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
		trxSvc.EXPECT().TransactionGetByPublicID(gomock.Any()).Return(nil, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.Id{Id: trxPubID.String()}
		res, err := h.TransactionDetailGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected service error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("err = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return 404 when transaction is not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		trxPubID := uuidPkg.NewUUIDV7()
		branchPubIDs := []uuidPkg.UUIDV7{uuidPkg.NewUUIDV7()}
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
		trxSvc.EXPECT().TransactionGetByPublicID(gomock.Any()).Return(nil, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.Id{Id: trxPubID.String()}
		res, err := h.TransactionDetailGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected 404 error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusNotFound; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return transacation detail on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		trxPubID := uuidPkg.NewUUIDV7()
		branchPubIDs := []uuidPkg.UUIDV7{uuidPkg.NewUUIDV7()}
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		trx := &dto.Transaction{
			ID:       1,
			PublicID: trxPubID,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).Return(branchPubIDs, nil)
		trxSvc.EXPECT().TransactionGetByPublicID(gomock.Any()).Return(trx, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.Id{Id: trxPubID.String()}
		res, err := h.TransactionDetailGet(context.Background(), req)
		if err != nil {
			t.Fatalf("expected nil error, got %+v", err)
		}
		if res == nil {
			t.Fatal("expected non-nil TransactionDetailRes, got nil")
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
	})
}
