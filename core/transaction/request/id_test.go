// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"net/http"
	"testing"

	"github.com/dedyf5/resik/ctx/lang/term"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	"go.uber.org/mock/gomock"
)

func TestId_ToParam(t *testing.T) {
	t.Run("Return 400 Bad Request when Id is not a valid UUIDv7", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		invalidID := "not-a-UUIDv7"
		req := &Id{Id: invalidID}

		gotParam, gotErr := req.ToParam(testCtx, resolver, permisEntity.PERMISSION_CODE_TRX_READ)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Errorf("expected non-nil error status, got nil")
		}
		if gotErr.Code != http.StatusBadRequest {
			t.Errorf("Code = %d, want %d", gotErr.Code, http.StatusBadRequest)
		}
		wantMsg := term.InvalidID.Localize(testCtx.Lang().Localizer)
		if gotErr.Message != wantMsg {
			t.Errorf("Message = %q, want %q", gotErr.Message, wantMsg)
		}
	})

	t.Run("Return error when resolver fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		validID := uuidPkg.NewUUIDV7()
		req := &Id{Id: validID.String()}
		wantErr := resPkg.NewStatusCode(http.StatusForbidden)

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_READ,
			).
			Return(nil, wantErr)

		gotParam, gotErr := req.ToParam(testCtx, resolver, permisEntity.PERMISSION_CODE_TRX_READ)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr != wantErr {
			t.Errorf("error = %+v, want %+v", gotErr, wantErr)
		}
	})

	t.Run("Map valid Id and permitted branch public IDs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		resolver := mockIdentity.NewMockIdentityResolver(ctrl)

		testCtx := newCtx()

		pubID := uuidPkg.NewUUIDV7()
		pubIDStr := pubID.String()
		req := &Id{Id: pubIDStr}

		branchID := uuidPkg.NewUUIDV7()
		wantBranches := []uuidPkg.UUIDV7{branchID}

		resolver.EXPECT().
			GetBranchPublicIDsByPermission(
				testCtx.Context,
				testCtx.UserClaims().UserID(),
				permisEntity.PERMISSION_CODE_TRX_DELETE,
			).
			Return(wantBranches, nil)

		gotParam, gotErr := req.ToParam(testCtx, resolver, permisEntity.PERMISSION_CODE_TRX_DELETE)
		if gotErr != nil {
			t.Errorf("expected nil error, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Errorf("expected non-nil param, got nil")
		}
		if gotParam.Ctx != testCtx {
			t.Errorf("Ctx = %v, want %v", gotParam.Ctx, testCtx)
		}
		if gotParam.PublicID == nil || !gotParam.PublicID.Equal(pubIDStr) {
			t.Errorf("PublicID = %s, want %s", gotParam.PublicID, pubIDStr)
		}
		if len(gotParam.BranchPublicIDs) != len(wantBranches) ||
			gotParam.BranchPublicIDs[0] != branchID {
			t.Errorf("BranchPublicIDs = %+v, want %+v", gotParam.BranchPublicIDs, wantBranches)
		}
	})
}
