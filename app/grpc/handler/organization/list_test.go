// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package organization

import (
	"context"
	"errors"
	"net/http"
	"testing"

	commonCore "github.com/dedyf5/resik/core/common"
	"github.com/dedyf5/resik/core/organization/dto"
	mockOrg "github.com/dedyf5/resik/core/organization/mock"
	reqOrgCore "github.com/dedyf5/resik/core/organization/request"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	logCtx "github.com/dedyf5/resik/ctx/log"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	resPkg "github.com/dedyf5/resik/pkg/response"
	mockValidator "github.com/dedyf5/resik/utils/validator/mock"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
)

func TestOrganizationHandler_OrganizationListGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(newLogger(), validator, nil, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.OrganizationListGet(context.Background(), &reqOrgCore.OrganizationListGet{})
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
		if got, want := gotStatus.Code, http.StatusInternalServerError; got != want {
			t.Errorf("code: %d, want: %d", got, want)
		}
	})

	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(newLogger(), validator, nil, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		res, err := h.OrganizationListGet(context.Background(), &reqOrgCore.OrganizationListGet{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected validation error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusBadRequest; got != want {
			t.Errorf("code: %d, want: %d", got, want)
		}
	})

	t.Run("Return error when ToParam fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		orgID := uint64(1)
		wantErr := resPkg.NewStatusCode(http.StatusUnauthorized)
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{orgID},
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().GetOrganizationIDsByPermission(gomock.Any(), gomock.Any(), permisEntity.PERMISSION_CODE_ORG_READ).Return(nil, wantErr)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.OrganizationListGet(context.Background(), &reqOrgCore.OrganizationListGet{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected ToParam error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusUnauthorized; got != want {
			t.Errorf("code: %d, want: %d", got, want)
		}
	})

	t.Run("Return error when service fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		orgID := uint64(1)
		orgIDs := []uint64{orgID}
		wantErr := resPkg.NewStatusCode(http.StatusUnauthorized)
		claims := &jwt.AuthClaims{
			OrganizationIDs: orgIDs,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().GetOrganizationIDsByPermission(gomock.Any(), gomock.Any(), permisEntity.PERMISSION_CODE_ORG_READ).Return(orgIDs, nil)
		orgSvc.EXPECT().OrganizationsGet(gomock.Any()).Return(nil, wantErr)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.OrganizationListGet(context.Background(), &reqOrgCore.OrganizationListGet{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected service error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusUnauthorized; got != want {
			t.Errorf("code: %d, want: %d", got, want)
		}
	})

	t.Run("Return organization list on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		orgIDs := []uint64{1}
		claims := &jwt.AuthClaims{
			OrganizationIDs: orgIDs,
		}

		svcRes := &dto.OrganizationsResult{
			Data:  []dto.Organization{{ID: 1}},
			Total: 1,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().GetOrganizationIDsByPermission(gomock.Any(), gomock.Any(), permisEntity.PERMISSION_CODE_ORG_READ).Return(orgIDs, nil)
		orgSvc.EXPECT().OrganizationsGet(gomock.Any()).Return(svcRes, nil)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		res, err := h.OrganizationListGet(context.Background(), &reqOrgCore.OrganizationListGet{})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if res == nil {
			t.Fatal("expected non-nil OrganizationListGetRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %v, want %v", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Errorf("Status.Message = %q, want %q", got, want)
		}
		if res.GetData() == nil {
			t.Error("expected non-nil Data, got nil")
		}
		if res.GetMeta() == nil {
			t.Error("expected non-nil Meta, got nil")
		}
	})
}
