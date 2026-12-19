// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"errors"
	"net/http"
	"testing"
	"time"

	commonCore "github.com/dedyf5/resik/core/common"
	"github.com/dedyf5/resik/ctx/lang/term"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func newValidBranch(orgID, branchID uuidPkg.UUIDV7, orgName, branchName string) *commonCore.Branch {
	orgIDStr := orgID.String()
	branchIDStr := branchID.String()

	return &commonCore.Branch{
		Id:   branchIDStr,
		Name: branchName,
		Organization: &commonCore.Organization{
			Id:   orgIDStr,
			Name: orgName,
		},
	}
}

func TestTransactionPost_ToEntity(t *testing.T) {
	t.Run("Return error when TransactedAt is invalid", func(t *testing.T) {
		testCtx := newCtx()

		req := &TransactionPost{
			TransactedAt: "not-rfc3339",
			BillTotal:    new(150000.0),
			Branch:       newValidBranch(uuidPkg.NewUUIDV7(), uuidPkg.NewUUIDV7(), "Org", "Branch"),
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		if gotEntity != nil {
			t.Errorf("expected nil entity, got %+v", gotEntity)
		}
		if gotErr == nil {
			t.Error("expected non-nil error status, got nil")
		}
	})

	t.Run("Return 400 when organization UUIDv7 is invalid", func(t *testing.T) {
		testCtx := newCtx()

		invalidOrgID := "bad-org-id"
		branchID := uuidPkg.NewUUIDV7()
		branchName := "Main Branch"
		orgName := "Resik HD"

		req := &TransactionPost{
			TransactedAt: datetimeStartStr,
			BillTotal:    new(10000.0),
			Branch: &commonCore.Branch{
				Id:   branchID.String32(),
				Name: branchName,
				Organization: &commonCore.Organization{
					Id:   invalidOrgID,
					Name: orgName,
				},
			},
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		if gotEntity != nil {
			t.Errorf("expected nil entity, got %+v", gotEntity)
		}
		if gotErr == nil {
			t.Fatal("expected non-nil error status, got nil")
		}
		if gotErr.Code != http.StatusBadRequest {
			t.Errorf("Code = %d, want %d", gotErr.Code, http.StatusBadRequest)
		}
	})

	t.Run("Return 400 when branch UUIDv7 is invalid", func(t *testing.T) {
		testCtx := newCtx()

		orgID := uuidPkg.NewUUIDV7()
		invalidBranchID := "bad-branch-id"
		branchName := "Main Branch"
		orgName := "Resik HD"

		req := &TransactionPost{
			TransactedAt: datetimeStartStr,
			BillTotal:    new(10000.0),
			Branch: &commonCore.Branch{
				Id:   invalidBranchID,
				Name: branchName,
				Organization: &commonCore.Organization{
					Id:   orgID.String32(),
					Name: orgName,
				},
			},
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		if gotEntity != nil {
			t.Errorf("expected nil entity, got %+v", gotEntity)
		}
		if gotErr == nil {
			t.Fatal("expected non-nil error status, got nil")
		}
		if gotErr.Code != http.StatusBadRequest {
			t.Errorf("Code = %d, want %d", gotErr.Code, http.StatusBadRequest)
		}
	})

	t.Run("Map valid payload and populate audit metadata", func(t *testing.T) {
		testCtx := newCtx()

		orgID := uuidPkg.NewUUIDV7()
		branchID := uuidPkg.NewUUIDV7()
		transactedStr := datetimeStartStr
		wantTransacted, _ := time.Parse(time.RFC3339, transactedStr)

		before := time.Now()
		req := &TransactionPost{
			TransactedAt: transactedStr,
			BillTotal:    new(20000.0),
			Branch:       newValidBranch(orgID, branchID, "Resik N", "Branch N"),
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		after := time.Now()

		if gotErr != nil {
			t.Fatalf("expected nil error, got %+v", gotErr)
		}
		if gotEntity == nil {
			t.Fatalf("expected non-nil entity, got nil")
		}

		wantUserPubID := testCtx.UserClaims().UserPublicID()
		if !gotEntity.OrganizationPublicID.Equal(orgID.String()) {
			t.Errorf("OrganizationPublicID = %v, want %v", gotEntity.OrganizationPublicID, orgID)
		}
		if gotEntity.OrganizationName != "Resik N" {
			t.Errorf("OrganizationName = %q, want %q", gotEntity.OrganizationName, "Resik N")
		}
		if !gotEntity.BranchPublicID.Equal(branchID.String()) {
			t.Errorf("BranchPublicID = %v, want %v", gotEntity.BranchPublicID, branchID)
		}
		if gotEntity.BranchName != "Branch N" {
			t.Errorf("BranchName = %q, want %q", gotEntity.BranchName, "Branch N")
		}
		if gotEntity.BillTotal != 20000.0 {
			t.Errorf("BillTotal = %v, want %v", gotEntity.BillTotal, 20000.0)
		}
		if !gotEntity.TransactedAt.Equal(wantTransacted) {
			t.Errorf("TransactedAt = %v, want %v", gotEntity.TransactedAt, wantTransacted)
		}
		if gotEntity.CreatedByPublicID != wantUserPubID || gotEntity.UpdatedByPublicID != wantUserPubID {
			t.Errorf("audit user IDs = (%v, %v), want (%v, %v)", gotEntity.CreatedByPublicID, gotEntity.UpdatedByPublicID, wantUserPubID, wantUserPubID)
		}
		if gotEntity.CreatedAt.Before(before) || gotEntity.CreatedAt.After(after) {
			t.Errorf("CreatedAt = %v outside [%v, %v]", gotEntity.CreatedAt, before, after)
		}
		if !gotEntity.UpdatedAt.Equal(gotEntity.CreatedAt) {
			t.Errorf("UpdatedAt = %v, want equal to CreatedAt %v", gotEntity.UpdatedAt, gotEntity.CreatedAt)
		}
	})
}

func TestTransactionPut_ToEntity(t *testing.T) {
	t.Run("Return error when base entity conversion fails", func(t *testing.T) {
		testCtx := newCtx()

		trxID := uuidPkg.NewUUIDV7()
		req := &TransactionPut{
			Id:           trxID.String(),
			TransactedAt: "invalid-format",
			BillTotal:    new(15000.0),
			Branch:       newValidBranch(uuidPkg.NewUUIDV7(), uuidPkg.NewUUIDV7(), "Org C", "Branch C"),
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		if gotEntity != nil {
			t.Errorf("expected nil entity, got %v", gotEntity)
		}
		if gotErr == nil {
			t.Fatal("expected non-nil error status, got nil")
		}
	})

	t.Run("Return 400 when transaction Id is invalid", func(t *testing.T) {
		testCtx := newCtx()

		invalidID := "not-a-uuidv7"
		req := &TransactionPut{
			Id:           invalidID,
			TransactedAt: datetimeStartStr,
			BillTotal:    new(3000.0),
			Branch:       newValidBranch(uuidPkg.NewUUIDV7(), uuidPkg.NewUUIDV7(), "Org A", "Branch A"),
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		if gotEntity != nil {
			t.Errorf("expected nil entity, got %+v", gotEntity)
		}
		if gotErr == nil {
			t.Fatal("expected non-nil error status, got nil")
		}
		if gotErr.Code != http.StatusBadRequest {
			t.Errorf("Code = %d, want %d", gotErr.Code, http.StatusBadRequest)
		}
	})

	t.Run("Map valid payload with PublicID and updated audit metadata", func(t *testing.T) {
		testCtx := newCtx()

		trxID := uuidPkg.NewUUIDV7()
		orgID := uuidPkg.NewUUIDV7()
		branchID := uuidPkg.NewUUIDV7()

		before := time.Now()
		req := &TransactionPut{
			Id:           trxID.String(),
			TransactedAt: datetimeStartStr,
			BillTotal:    new(12000.0),
			Branch:       newValidBranch(orgID, branchID, "Org B", "Branch B"),
		}

		gotEntity, gotErr := req.ToEntity(testCtx)
		after := time.Now()

		if gotErr != nil {
			t.Fatalf("expected nil error, got %+v", gotErr)
		}
		if gotEntity == nil {
			t.Fatalf("expected non-nil entity, got nil")
		}

		wantUserPubID := testCtx.UserClaims().UserPublicID()
		if !gotEntity.PublicID.Equal(trxID.String()) {
			t.Errorf("PublicID = %v, want %v", gotEntity.PublicID, trxID)
		}
		if !gotEntity.BranchPublicID.Equal(branchID.String()) {
			t.Errorf("BranchPublicID = %v, want %v", gotEntity.BranchPublicID, branchID)
		}
		if gotEntity.UpdatedByPublicID != wantUserPubID {
			t.Errorf("UpdatedByPublicID = %v, want %v", gotEntity.UpdatedByPublicID, wantUserPubID)
		}
		if gotEntity.UpdatedAt.Before(before) || gotEntity.UpdatedAt.After(after) {
			t.Errorf("UpdatedAt = %v outside [%v, %v]", gotEntity.UpdatedAt, before, after)
		}
	})
}

func TestInvalidID(t *testing.T) {
	testCtx := newCtx()
	cause := errors.New("invalid uuid")

	got := invalidID(testCtx, cause)
	if got == nil {
		t.Fatal("expected non-nil error status, got nil")
	}
	if got.Code != http.StatusBadRequest {
		t.Errorf("Code = %d, want %d", got.Code, http.StatusBadRequest)
	}
	wantMsg := term.InvalidID.Localize(testCtx.Lang().Localizer)
	if got.Message != wantMsg {
		t.Errorf("Message = %q, want %q", got.Message, wantMsg)
	}
}
