// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package organization

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	commonCore "github.com/dedyf5/resik/core/common"
	dtoOrg "github.com/dedyf5/resik/core/organization/dto"
	mockOrg "github.com/dedyf5/resik/core/organization/mock"
	reqOrgCore "github.com/dedyf5/resik/core/organization/request"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/jwt"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	logCtx "github.com/dedyf5/resik/ctx/log"
	configEntity "github.com/dedyf5/resik/entities/config"
	orgEntity "github.com/dedyf5/resik/entities/organization"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	validatorUtil "github.com/dedyf5/resik/utils/validator"
	mockValidator "github.com/dedyf5/resik/utils/validator/mock"
	"go.uber.org/mock/gomock"
	"golang.org/x/text/language"
	"google.golang.org/grpc/codes"
)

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

func TestOrganizationHandler_OrganizationDetailGet(t *testing.T) {
	t.Run("Return error when newCtx fails", func(t *testing.T) {
		wantErr := resPkg.NewStatusCode(http.StatusInternalServerError)

		h := New(&logCtx.Log{}, &validatorUtil.Validate{}, nil, nil)
		h.newCtx = func(_ context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return nil, wantErr
		}

		res, err := h.OrganizationDetailGet(context.Background(), &reqOrgCore.OrganizationDetailGet{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want %v", err, wantErr)
		}
	})

	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		orgSvc := mockOrg.NewMockIService(ctrl)
		validator := mockValidator.NewMockIValidate(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(wantErr)

		logger := newLogger()
		h := New(logger, validator, nil, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		res, err := h.OrganizationDetailGet(context.Background(), &reqOrgCore.OrganizationDetailGet{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Error("expected validation error, got nil")
		}
		if got, want := err.Error(), wantErr.Error(); got != want {
			t.Errorf("error = %q, want %q", got, want)
		}
	})

	t.Run("Return error when getting organization ID fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		orgPubID := uuidPkg.NewUUIDV7()

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, nil), nil
		}

		req := &reqOrgCore.OrganizationDetailGet{
			Id: orgPubID.String(),
		}
		res, err := h.OrganizationDetailGet(context.Background(), req)
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Fatal("expected service error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusUnauthorized; got != want {
			t.Errorf("status code = %d, want %d", got, want)
		}
	})

	t.Run("Return error when service returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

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
				permisEntity.PERMISSION_CODE_ORG_READ,
				orgEntity.TABLE_NAME,
				orgPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), orgEntity.TABLE_NAME, orgPubID).Return(orgID, nil)
		orgSvc.EXPECT().OrganizationGetByID(gomock.Any(), gomock.Any()).Return(nil, wantErr)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqOrgCore.OrganizationDetailGet{
			Id: orgPubID.String(),
		}
		res, err := h.OrganizationDetailGet(context.Background(), req)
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

	t.Run("Return 404 when organization is not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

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
				permisEntity.PERMISSION_CODE_ORG_READ,
				orgEntity.TABLE_NAME,
				orgPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), orgEntity.TABLE_NAME, orgPubID).Return(orgID, nil)
		orgSvc.EXPECT().OrganizationGetByID(gomock.Any(), orgID).Return(nil, nil)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqOrgCore.OrganizationDetailGet{
			Id: orgPubID.String(),
		}
		res, err := h.OrganizationDetailGet(context.Background(), req)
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
		if got, want := gotStatus.Code, http.StatusNotFound; got != want {
			t.Errorf("code = %d, want %d", got, want)
		}
	})

	t.Run("Return organization detail on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		validator := mockValidator.NewMockIValidate(ctrl)
		orgSvc := mockOrg.NewMockIService(ctrl)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		orgID := uint64(1)
		orgPubID := uuidPkg.NewUUIDV7()
		claims := &jwt.AuthClaims{
			OrganizationIDs: []uint64{orgID},
		}
		dto := &dtoOrg.Organization{
			ID: orgID,
		}

		validator.EXPECT().Struct(gomock.Any(), gomock.Any()).Return(nil)
		resolver.EXPECT().
			HasAccessByPublicID(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				permisEntity.PERMISSION_CODE_ORG_READ,
				orgEntity.TABLE_NAME,
				orgPubID,
			).
			Return(true, nil)
		resolver.EXPECT().Resolve(gomock.Any(), orgEntity.TABLE_NAME, orgPubID).Return(orgID, nil)
		orgSvc.EXPECT().OrganizationGetByID(gomock.Any(), orgID).Return(dto, nil)

		h := New(newLogger(), validator, resolver, orgSvc)
		h.newCtx = func(c context.Context, log *logCtx.Log) (*ctx.Ctx, *resPkg.Status) {
			return newCtx(t, c, log, claims), nil
		}

		req := &reqOrgCore.OrganizationDetailGet{
			Id: orgPubID.String(),
		}
		res, err := h.OrganizationDetailGet(context.Background(), req)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if res == nil {
			t.Fatalf("expected non-nil OrganizationDetailGetRes, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Fatalf("status.code = %s, want %s", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), codes.OK.String(); got != want {
			t.Fatalf("status.message = %q, want %q", got, want)
		}
		if res.GetData() == nil {
			t.Fatalf("expected non-nil data, got nil")
		}
	})
}
