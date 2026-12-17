// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"context"
	"net/http"
	"testing"

	"github.com/dedyf5/resik/ctx"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	"github.com/dedyf5/resik/pkg/goku"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"go.uber.org/mock/gomock"
)

func TestOrganizationListGet_ToParam(t *testing.T) {
	t.Run("Return error status when resolver fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockResolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := &ctx.Ctx{Context: context.Background()}
		wantErr := resPkg.NewStatusCode(http.StatusForbidden)
		req := &OrganizationListGet{}

		mockResolver.EXPECT().
			GetOrganizationIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_ORG_READ,
			).Return(nil, wantErr)

		gotParam, gotErr := req.ToParam(testCtx, mockResolver)
		if gotParam != nil {
			t.Errorf("expected nil param on error, got %+v", gotParam)
		}
		if gotErr != wantErr {
			t.Errorf("error = %+v, want %+v", gotErr, wantErr)
		}
	})

	t.Run("Default order to name when Order is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockResolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := &ctx.Ctx{Context: context.Background()}
		orgID := uint64(1)
		req := &OrganizationListGet{}

		mockResolver.EXPECT().
			GetOrganizationIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_ORG_READ,
			).Return([]uint64{orgID}, nil)

		gotParam, gotErr := req.ToParam(testCtx, mockResolver)
		if gotErr != nil {
			t.Fatalf("expected nil error, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Fatal("expected non-nil param, got nil")
		}
		if gotParam.Ctx != testCtx {
			t.Errorf("Ctx missmatch: got %v, want %v", gotParam.Ctx, testCtx)
		}
		if len(gotParam.OrganizationIDs) != 1 || gotParam.OrganizationIDs[0] != orgID {
			t.Errorf("OrganizationIDs = %+v, want [%v]", gotParam.OrganizationIDs, orgID)
		}
		wantOrders := goku.OrdersBuilder("name")
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Orders len = %d, want %d (%+v)", gotLength, wantLength, gotParam.Orders)
		}
	})

	t.Run("Use custom order and filter fields when provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockResolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := &ctx.Ctx{Context: context.Background()}
		order := "-created_at"
		search := "pelem"
		page := int32(2)
		limit := int32(25)
		req := &OrganizationListGet{
			Order:  &order,
			Search: search,
			Page:   &page,
			Limit:  &limit,
		}

		mockResolver.EXPECT().
			GetOrganizationIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_ORG_READ,
			).Return([]uint64{}, nil)

		gotParam, gotErr := req.ToParam(testCtx, mockResolver)
		if gotErr != nil {
			t.Fatalf("expected nil error, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Fatal("expected non-nil param, got nil")
		}
		if gotSearch := gotParam.Filter.Search; gotSearch != search {
			t.Errorf("Filter.Search = %q, want %q", gotSearch, search)
		}
		if gotPage := gotParam.Filter.PageOrDefault(); gotPage != int(page) {
			t.Errorf("Filter.PageOrDefault() = %d, want %d", gotPage, page)
		}
		if gotLimit := gotParam.Filter.LimitOrDefault(); gotLimit != int(limit) {
			t.Errorf("Filter.LimitOrDefault() = %d, want %d", gotLimit, limit)
		}
	})
}
