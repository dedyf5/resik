// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package service

import (
	"net/http"

	trxDTO "github.com/dedyf5/resik/core/transaction/dto"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/ctx/lang/term"
	"github.com/dedyf5/resik/entities/branch"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	trxEntity "github.com/dedyf5/resik/entities/transaction"
	paramTrx "github.com/dedyf5/resik/entities/transaction/param"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

// TransactionInsert verifies branch create access and branch-organization membership before
// processing a new transaction entity.
func (s *Service) TransactionInsert(ctx *ctx.Ctx, trx *trxEntity.Transaction) (ok bool, err *resPkg.Status) {
	_, err = s.HasAccessBranch(ctx, &trx.BranchPublicID, permisEntity.PERMISSION_CODE_TRX_CREATE)
	if err != nil {
		return false, err
	}

	_, err = s.ValidateBranchOrganization(ctx, &trx.BranchPublicID, &trx.OrganizationPublicID)
	if err != nil {
		return false, err
	}

	ok, err = s.transactionRepo.TransactionInsert(ctx, trx)
	return
}

// TransactionUpdate verifies update permission on the existing transaction's branch as well
// as the target branch and its organization before updating the transaction record.
func (s *Service) TransactionUpdate(ctx *ctx.Ctx, trx *trxEntity.Transaction) (ok bool, err *resPkg.Status) {
	permissionCode := permisEntity.PERMISSION_CODE_TRX_UPDATE

	branchPublicIDs, err := s.resolver.GetBranchPublicIDsByPermission(
		ctx.Context,
		ctx.UserClaims().UserID(),
		permissionCode,
	)
	if err != nil {
		return false, err
	}
	if len(branchPublicIDs) == 0 {
		return false, resPkg.NewStatusMessage(
			http.StatusForbidden,
			term.AccessDenied.Localize(ctx.Lang().Localizer),
			nil,
		)
	}

	trxBefore, err := s.transactionRepo.TransactionGetByPublicID(&paramTrx.TransactionPublicID{
		Ctx:             ctx,
		BranchPublicIDs: branchPublicIDs,
		PublicID:        &trx.PublicID,
	})
	if err != nil {
		return false, err
	}
	if trxBefore == nil {
		return false, resPkg.NewStatusMessage(
			http.StatusNotFound,
			term.NotFoundVal.Localize(
				ctx.Lang().Localizer,
				term.Transaction.Localize(ctx.Lang().Localizer),
			),
			nil,
		)
	}

	_, err = s.HasAccessBranch(ctx, &trx.BranchPublicID, permissionCode)
	if err != nil {
		return false, err
	}

	_, err = s.ValidateBranchOrganization(ctx, &trx.BranchPublicID, &trx.OrganizationPublicID)
	if err != nil {
		return false, err
	}

	ok, err = s.transactionRepo.TransactionUpdate(ctx, trx)
	return
}

// HasAccessBranch checks whether the current user holds the specified permission for
// the given branch public ID.
func (s *Service) HasAccessBranch(ctx *ctx.Ctx, branchPublicID *uuidPkg.UUIDV7, permissionCode permisEntity.PERMISSION_CODE) (ok bool, err *resPkg.Status) {
	return s.resolver.HasAccessByPublicID(
		ctx.Context, ctx.Lang(), ctx.UserClaims().UserID(),
		permissionCode,
		branch.TABLE_NAME,
		*branchPublicID,
	)
}

// ValidateBranchOrganization ensures the branch exists and belongs to the specified organization,
// returning HTTP 422 Unprocessable Entity when the branch is not found.
func (s *Service) ValidateBranchOrganization(ctx *ctx.Ctx, branchPublicID, orgPublicID *uuidPkg.UUIDV7) (ok bool, err *resPkg.Status) {
	branch, err := s.organizationRepo.BranchGetByPublicID(ctx, branchPublicID)
	if err != nil {
		return false, err
	}
	if branch == nil {
		return false, resPkg.NewStatusError(
			http.StatusUnprocessableEntity,
			nil,
		)
	}
	return branch.IsBelongToOrganization(orgPublicID)
}

// TransactionGetByPublicID retrieves a single transaction by its public ID and enriches
// it with creator and updater user records. It returns nil without error when the transaction
// does not exist.
func (s *Service) TransactionGetByPublicID(param *paramTrx.TransactionPublicID) (res *trxDTO.Transaction, err *resPkg.Status) {
	transaction, err := s.transactionRepo.TransactionGetByPublicID(param)
	if err != nil {
		return nil, err
	}

	if transaction == nil {
		return nil, nil
	}

	users, err := s.userRepo.UsersGetByPublicIDs(param.Ctx, transaction.UniqueAllUserPublicIDs())
	if err != nil {
		return nil, err
	}

	resDTO := trxDTO.TransactionFromEntity(*transaction, users.UniquePublicIDMap())
	return &resDTO, nil
}

// TransactionsGet retrieves a paginated list of transactions and enriches each item with
// creator and updater user records. It returns dto.TransactionsResultEmpty when no matching
// transactions are found.
func (s *Service) TransactionsGet(param *paramTrx.TransactionsGet) (res *trxDTO.TransactionsResult, err *resPkg.Status) {
	total, err := s.transactionRepo.TransactionsGetTotal(param)
	if err != nil {
		return nil, err
	}

	if total == 0 {
		return &trxDTO.TransactionsResultEmpty, nil
	}

	transactions, err := s.transactionRepo.TransactionsGetData(param)
	if err != nil {
		return nil, err
	}

	if len(transactions) == 0 {
		return &trxDTO.TransactionsResultEmpty, nil
	}

	users, err := s.userRepo.UsersGetByPublicIDs(
		param.Ctx,
		transactions.GetTableAuthors().UniqueAllUserPublicIDs(),
	)
	if err != nil {
		return nil, err
	}

	return &trxDTO.TransactionsResult{
		Data:  trxDTO.TransactionsFromEntity(transactions, users.UniquePublicIDMap()),
		Total: total,
	}, nil
}

// TransactionDelete verifies that the transaction exists before deleting it, returning
// HTTP 404 Not Found when no matching record is found.
func (s *Service) TransactionDelete(param *paramTrx.TransactionPublicID) (ok bool, err *resPkg.Status) {
	trx, err := s.transactionRepo.TransactionGetByPublicID(param)
	if err != nil {
		return false, err
	}
	if trx == nil {
		return false, resPkg.NewStatusError(
			http.StatusNotFound,
			nil,
		)
	}
	return s.transactionRepo.TransactionDelete(param)
}

// OrganizationOmzetGet retrieves paginated organization revenue (omzet) data along with
// its total row count.
func (s *Service) OrganizationOmzetGet(param *paramTrx.OrganizationOmzetGet) (res *trxDTO.OrganizationOmzet, err *resPkg.Status) {
	total, err := s.transactionRepo.OrganizationOmzetGetTotal(param)
	if err != nil {
		return nil, err
	}
	data, err := s.transactionRepo.OrganizationOmzetGetData(param)
	if err != nil {
		return nil, err
	}
	return &trxDTO.OrganizationOmzet{
		Data:  data,
		Total: total,
	}, nil
}

// BranchOmzetGet retrieves paginated branch revenue (omzet) data along with its total row count.
func (s *Service) BranchOmzetGet(param *paramTrx.BranchOmzetGet) (res *trxDTO.BranchOmzet, err *resPkg.Status) {
	total, err := s.transactionRepo.BranchOmzetGetTotal(param)
	if err != nil {
		return nil, err
	}
	data, err := s.transactionRepo.BranchOmzetGetData(param)
	if err != nil {
		return nil, err
	}
	return &trxDTO.BranchOmzet{
		Data:  data,
		Total: total,
	}, nil
}
