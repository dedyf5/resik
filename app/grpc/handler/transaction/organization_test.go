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

func TestTransactionHandler_OrganizationOmzetGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.OrganizationOmzetGet(context.Background(), &reqTrxCore.OrganizationOmzetGet{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, wantErr.Code; got != want {
			t.Errorf("Code = %d, want %d", got, want)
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

		res, err := h.OrganizationOmzetGet(context.Background(), &reqTrxCore.OrganizationOmzetGet{})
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
		if got, want := gotStatus.Code, wantErr.Code; got != want {
			t.Errorf("Code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when getting organization ID fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		orgPubID := uuidPkg.NewUUIDV7()

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		req := &reqTrxCore.OrganizationOmzetGet{
			OrganizationId: orgPubID.String(),
		}
		res, err := h.OrganizationOmzetGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusUnauthorized; got != want {
			t.Errorf("Code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when ToParam fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		orgID := uint64(1)
		orgPubID := uuidPkg.NewUUIDV7()
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{orgID},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
				gomock.Any(),
				orgPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), gomock.Any(), orgPubID).Return(orgID, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.OrganizationOmzetGet{
			OrganizationId: orgPubID.String(),
			DatetimeStart:  "invalid-datetime",
		}
		res, err := h.OrganizationOmzetGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected error, got nil")
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		orgID := uint64(1)
		orgPubID := uuidPkg.NewUUIDV7()
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{orgID},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
				gomock.Any(),
				orgPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), gomock.Any(), orgPubID).Return(orgID, nil)
		trxSvc.EXPECT().OrganizationOmzetGet(gomock.Any()).Return(nil, wantErr)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.OrganizationOmzetGet{
			OrganizationId: orgPubID.String(),
		}
		res, err := h.OrganizationOmzetGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, wantErr.Code; got != want {
			t.Errorf("Code = %d, want %d", got, want)
		}
	})

	t.Run("Return organization omzet on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator, resolver, trxSvc := newVRS(ctrl)
		orgID := uint64(1)
		orgPubID := uuidPkg.NewUUIDV7()
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{orgID},
		}
		svcRes := &dto.OrganizationOmzet{
			Total: 0,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_TRX_READ,
				gomock.Any(),
				orgPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), gomock.Any(), orgPubID).Return(orgID, nil)
		trxSvc.EXPECT().OrganizationOmzetGet(gomock.Any()).Return(svcRes, nil)

		h := New(config.Config{}, newLogger(), validator, resolver, trxSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqTrxCore.OrganizationOmzetGet{
			OrganizationId: orgPubID.String(),
		}
		res, err := h.OrganizationOmzetGet(context.Background(), req)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if res == nil {
			t.Fatalf("expected non-nil OrganizationOmzetGetRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %v, want %v", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Errorf("Status.Message = %q, want %q", got, want)
		}
		if res.GetData() == nil {
			t.Errorf("expected non-nil Data, got nil")
		}
		if res.GetMeta() == nil {
			t.Errorf("expected non-nil Meta, got nil")
		}
	})
}
