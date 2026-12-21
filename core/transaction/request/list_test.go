// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"net/http"
	"testing"
	"time"

	permisEntity "github.com/dedyf5/resik/entities/permission"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	"github.com/dedyf5/resik/pkg/goku"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	"go.uber.org/mock/gomock"
)

func TestTransactionListGet_ToParam(t *testing.T) {
	t.Run("Return error when resolver fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		req := &TransactionListGet{
			DatetimeStart: new(datetimeStartStr),
			DatetimeEnd:   new(datetimeEndStr),
		}
		wantErr := resPkg.NewStatusCode(http.StatusForbidden)

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return(nil, wantErr)

		gotParam, gotErr := req.ToParam(testCtx, resolver)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr != wantErr {
			t.Errorf("error = %+v, wantErr %+v", gotErr, wantErr)
		}
	})

	t.Run("Return error when DatetimeStart is invalid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		req := &TransactionListGet{
			DatetimeStart: new("invalid-start"),
			DatetimeEnd:   new(datetimeEndStr),
		}

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return([]uuidPkg.UUIDV7{uuidPkg.NewUUIDV7()}, nil)

		gotParam, gotErr := req.ToParam(testCtx, resolver)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Errorf("expected non-nil error status, got nil")
		}
	})

	t.Run("Return error when DatetimeEnd is invalid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		req := &TransactionListGet{
			DatetimeStart: new(datetimeStartStr),
			DatetimeEnd:   new("invalid-end"),
		}

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return([]uuidPkg.UUIDV7{uuidPkg.NewUUIDV7()}, nil)

		gotParam, gotErr := req.ToParam(testCtx, resolver)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Errorf("expected non-nil error status, got nil")
		}
	})

	t.Run("Default order to -transacted_at when Order is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		branchID := uuidPkg.NewUUIDV7()
		wantBranches := []uuidPkg.UUIDV7{branchID}

		startStr := datetimeStartStr
		endStr := datetimeEndStr
		search := "pos"
		page := int32(2)
		limit := int32(25)

		req := &TransactionListGet{
			DatetimeStart: &startStr,
			DatetimeEnd:   &endStr,
			Search:        search,
			Page:          &page,
			Limit:         &limit,
		}

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return(wantBranches, nil)

		gotParam, gotErr := req.ToParam(testCtx, resolver)
		if gotErr != nil {
			t.Errorf("expected nil error status, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Error("expected non-nil param, got nil")
		}

		wantStart, _ := time.Parse(time.RFC3339, startStr)
		wantEnd, _ := time.Parse(time.RFC3339, endStr)
		wantOrders := goku.OrdersBuilder("-transacted_at")

		if gotParam.Ctx != testCtx {
			t.Errorf("Ctx = %+v, want %+v", gotParam.Ctx, testCtx)
		}
		if len(gotParam.BranchPublicIDs) != 1 || gotParam.BranchPublicIDs[0] != branchID {
			t.Errorf("BranchPublicIDs = %+v, want %+v", gotParam.BranchPublicIDs, wantBranches)
		}
		if gotParam.DatetimeStart == nil || !gotParam.DatetimeStart.Equal(wantStart) {
			t.Errorf("DatetimeStart = %+v, want %+v", gotParam.DatetimeStart, wantStart)
		}
		if gotParam.DatetimeEnd == nil || !gotParam.DatetimeEnd.Equal(wantEnd) {
			t.Errorf("DatetimeEnd = %+v, want %+v", gotParam.DatetimeEnd, wantEnd)
		}
		if filter := gotParam.Filter; filter.Search != search ||
			filter.PageOrDefault() != int(page) ||
			filter.LimitOrDefault() != int(limit) {
			t.Errorf("Filter = %+v, want Search=%q Page=%d Limit=%d", filter, search, page, limit)
		}
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Order length = %d, want %d", gotLength, wantLength)
		}
	})

	t.Run("Use custom order when provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		order := "bill_total"
		req := &TransactionListGet{
			DatetimeStart: new(datetimeStartStr),
			DatetimeEnd:   new(datetimeEndStr),
			Order:         &order,
		}

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return([]uuidPkg.UUIDV7{}, nil)

		gotParam, gotErr := req.ToParam(testCtx, resolver)
		if gotErr != nil {
			t.Errorf("expected nil error status, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Error("expected non-nil param, got nil")
		}

		wantOrders := goku.OrdersBuilder(order)
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Order length = %d, want %d", gotLength, wantLength)
		}
	})
}
