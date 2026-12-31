// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/dedyf5/resik/config"
	commonCore "github.com/dedyf5/resik/core/common"
	reqTrxCore "github.com/dedyf5/resik/core/transaction/request"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	logCtx "github.com/dedyf5/resik/ctx/log"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
)

func validTransactionPostReq() *reqTrxCore.TransactionPost {
	return &reqTrxCore.TransactionPost{
		Branch: &commonCore.Branch{
			Id: uuidPkg.NewUUIDV7().String32(),
			Organization: &commonCore.Organization{
				Id: uuidPkg.NewUUIDV7().String32(),
			},
		},
		BillTotal:    new(10000.0),
		TransactedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func TestTransactionHandler_TransactionPost(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.TransactionPost(context.Background(), &reqTrxCore.TransactionPost{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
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

		res, err := h.TransactionPost(context.Background(), &reqTrxCore.TransactionPost{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return error when ToEntity fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionPost(context.Background(), &reqTrxCore.TransactionPost{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusBadRequest; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		trxSvc.EXPECT().TransactionInsert(gomock.Any(), gomock.Any()).Return(false, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionPost(context.Background(), validTransactionPostReq())
		if res != nil {
			t.Errorf("expected nil response, got %v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want = %v", err, wantErr)
		}
	})

	t.Run("Return created transaction ID on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		trxSvc.EXPECT().TransactionInsert(gomock.Any(), gomock.Any()).Return(true, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionPost(context.Background(), validTransactionPostReq())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res == nil {
			t.Fatal("expected non-nil StatusAndId, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %s, want %s", got, want)
		}
		if res.GetStatus().GetMessage() == "" {
			t.Error("expected non-empty Status.Message")
		}
		if res.GetData().GetId() == "" {
			t.Error("expected non-empty Data.Id")
		}
	})
}

func validTransactionPutReq(trxPubID *uuidPkg.UUIDV7) *reqTrxCore.TransactionPut {
	return &reqTrxCore.TransactionPut{
		Id: trxPubID.String32(),
		Branch: &commonCore.Branch{
			Id: uuidPkg.NewUUIDV7().String32(),
			Organization: &commonCore.Organization{
				Id: uuidPkg.NewUUIDV7().String32(),
			},
		},
		BillTotal:    new(1500.0),
		TransactedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func TestTransactionHandler_TransactionPut(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.TransactionPut(context.Background(), &reqTrxCore.TransactionPut{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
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

		res, err := h.TransactionPut(context.Background(), &reqTrxCore.TransactionPut{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return error when ToEntity fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionPut(context.Background(), &reqTrxCore.TransactionPut{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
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
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		trxSvc.EXPECT().TransactionUpdate(gomock.Any(), gomock.Any()).Return(false, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionPut(context.Background(), validTransactionPutReq(&trxPubID))
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return updated transaction ID on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		trxPubID := uuidPkg.NewUUIDV7()
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{1},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		trxSvc.EXPECT().TransactionUpdate(gomock.Any(), gomock.Any()).Return(true, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.TransactionPut(context.Background(), validTransactionPutReq(&trxPubID))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res == nil {
			t.Fatal("expected non-nil StatusAndId, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %s, want %s", got, want)
		}
		if res.GetStatus().GetMessage() == "" {
			t.Error("expected non-empty Status.Message")
		}
		if got, want := res.GetData().GetId(), trxPubID.String32(); got != want {
			t.Errorf("Data.Id = %q, want %q", got, want)
		}
	})
}
